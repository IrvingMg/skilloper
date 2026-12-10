package services

import (
	cryptorand "crypto/rand"
	"errors"
	"math/big"
	"strings"
	"time"

	"gorm.io/gorm"

	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

// inviteAlphabet leaves out look-alike characters (0/O, 1/I/L).
const (
	inviteAlphabet   = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	inviteCodeLength = 12
	inviteGroupSize  = 4
)

// InviteService holds the admin operations on Invites.
type InviteService struct {
	db     *gorm.DB
	expiry time.Duration
}

func NewInviteService(db *gorm.DB, expiry time.Duration) *InviteService {
	return &InviteService{db: db, expiry: expiry}
}

func (s *InviteService) Create(adminID uint, req models.CreateInviteRequest) (*models.InviteResponse, error) {
	plan := req.Plan
	if plan == "" {
		plan = models.PlanFree
	}
	if !models.ValidPlan(plan) {
		return nil, apperrors.ErrInvalidPlan
	}
	code, err := newInviteCode()
	if err != nil {
		return nil, apperrors.NewInternalError("INVITE_CODE_FAILED", "failed to create invite code", err)
	}
	invite := models.Invite{
		Code:        code,
		Plan:        plan,
		CreatedByID: adminID,
		ExpiresAt:   time.Now().Add(s.expiry),
	}
	if err := s.db.Create(&invite).Error; err != nil {
		return nil, apperrors.NewDatabaseError("INVITE_CREATE_FAILED", "failed to create invite", err)
	}
	response := toInviteResponse(invite)
	return &response, nil
}

// ListPending returns the Invites that can still be used, newest first.
func (s *InviteService) ListPending() ([]models.InviteResponse, error) {
	var invites []models.Invite
	if err := pendingInvites(s.db).Order("created_at DESC, id DESC").Find(&invites).Error; err != nil {
		return nil, apperrors.NewDatabaseError("FETCH_INVITES_FAILED", "failed to fetch invites", err)
	}
	result := make([]models.InviteResponse, 0, len(invites))
	for _, inv := range invites {
		result = append(result, toInviteResponse(inv))
	}
	return result, nil
}

func (s *InviteService) Revoke(id uint) error {
	result := pendingInvites(s.db.Model(&models.Invite{})).Where("id = ?", id).Update("revoked_at", time.Now())
	if result.Error != nil {
		return apperrors.NewDatabaseError("INVITE_REVOKE_FAILED", "failed to revoke invite", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.ErrInviteNotFound
	}
	return nil
}

func pendingInvites(db *gorm.DB) *gorm.DB {
	return db.Where("used_at IS NULL AND revoked_at IS NULL AND expires_at > ?", time.Now())
}

// findPendingInvite looks up an Invite by the code as typed; every bad state gets the same error.
func findPendingInvite(db *gorm.DB, typed string) (*models.Invite, error) {
	code := normalizeInviteCode(typed)
	if len(code) != inviteCodeLength {
		return nil, apperrors.ErrInvalidInvite
	}
	var invite models.Invite
	if err := pendingInvites(db).Where("code = ?", code).First(&invite).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrInvalidInvite
		}
		return nil, apperrors.NewDatabaseError("INVITE_LOOKUP_FAILED", "failed to look up invite", err)
	}
	return &invite, nil
}

// claimInvite marks the Invite used by userID only if it is still pending, so one code makes one account.
func claimInvite(tx *gorm.DB, inviteID, userID uint) error {
	now := time.Now()
	result := pendingInvites(tx.Model(&models.Invite{})).Where("id = ?", inviteID).
		Updates(map[string]any{"used_at": now, "used_by_id": userID})
	if result.Error != nil {
		return apperrors.NewDatabaseError("INVITE_CLAIM_FAILED", "failed to use invite", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.ErrInvalidInvite
	}
	return nil
}

func normalizeInviteCode(typed string) string {
	return strings.ToUpper(strings.Join(strings.FieldsFunc(typed, func(r rune) bool {
		return r == '-' || r == ' '
	}), ""))
}

func newInviteCode() (string, error) {
	var sb strings.Builder
	limit := big.NewInt(int64(len(inviteAlphabet)))
	for range inviteCodeLength {
		n, err := cryptorand.Int(cryptorand.Reader, limit)
		if err != nil {
			return "", err
		}
		sb.WriteByte(inviteAlphabet[n.Int64()])
	}
	return sb.String(), nil
}

// formatInviteCode shows a code as XXXX-XXXX-XXXX.
func formatInviteCode(code string) string {
	groups := make([]string, 0, len(code)/inviteGroupSize)
	for i := 0; i < len(code); i += inviteGroupSize {
		groups = append(groups, code[i:min(i+inviteGroupSize, len(code))])
	}
	return strings.Join(groups, "-")
}

func toInviteResponse(inv models.Invite) models.InviteResponse {
	return models.InviteResponse{
		ID:        inv.ID,
		Code:      formatInviteCode(inv.Code),
		Plan:      inv.Plan,
		CreatedAt: inv.CreatedAt,
		ExpiresAt: inv.ExpiresAt,
	}
}
