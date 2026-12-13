import 'package:material_ui/material_ui.dart';

import '../models/admin_user.dart';
import '../models/invite.dart';
import '../models/plan.dart';
import '../services/api_service.dart';
import '../theme/app_colors.dart';
import '../theme/app_icons.dart';
import '../utils/date_formatter.dart';
import '../utils/snackbar_helper.dart';
import '../utils/web_clipboard.dart';
import '../widgets/plan_selector.dart';
import '../widgets/settings_page.dart';
import '../widgets/settings_section.dart';

/// Admin-only list of pending Invites and of users with a control for each user's Plan.
class AdminUsersScreen extends StatefulWidget {
  const AdminUsersScreen({super.key});

  @override
  State<AdminUsersScreen> createState() => _AdminUsersScreenState();
}

class _AdminUsersScreenState extends State<AdminUsersScreen> {
  final ApiService _apiService = ApiService();
  List<AdminUser> _users = [];
  List<Invite> _invites = [];
  final Set<int> _updating = {};
  bool _isLoading = true;
  bool _creatingInvite = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _isLoading = true;
      _error = null;
    });
    try {
      final users = await _apiService.getUsers();
      final invites = await _apiService.getInvites();
      if (mounted) {
        setState(() {
          _users = users;
          _invites = invites;
        });
      }
    } on Exception catch (e) {
      if (mounted) setState(() => _error = formatErrorMessage(e.toString()));
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  Future<void> _setPlan(AdminUser user, Plan plan) async {
    setState(() => _updating.add(user.id));
    try {
      final updated = await _apiService.setPlan(user.id, plan);
      if (mounted) {
        setState(() {
          _users = [
            for (final u in _users)
              if (u.id == updated.id) updated else u,
          ];
        });
      }
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
    } finally {
      if (mounted) setState(() => _updating.remove(user.id));
    }
  }

  Future<void> _createInvite() async {
    final plan = await showDialog<Plan>(
      context: context,
      builder: (context) => const _NewInviteDialog(),
    );
    if (plan == null || !mounted) return;
    setState(() => _creatingInvite = true);
    try {
      final invite = await _apiService.createInvite(plan);
      if (mounted) setState(() => _invites = [invite, ..._invites]);
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
    } finally {
      if (mounted) setState(() => _creatingInvite = false);
    }
  }

  Future<void> _revokeInvite(Invite invite) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Revoke invite?'),
        content: Text('${invite.code} will stop working.'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            style: TextButton.styleFrom(foregroundColor: AppColors.error),
            child: const Text('Revoke'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    try {
      await _apiService.revokeInvite(invite.id);
      if (mounted) {
        setState(
          () => _invites = [
            for (final i in _invites)
              if (i.id != invite.id) i,
          ],
        );
      }
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
    }
  }

  Future<void> _copy(String text, String what) async {
    final copied = await copyToClipboard(text);
    if (!mounted) return;
    if (copied) {
      showCopySuccessSnackBar(context, '$what copied');
    } else {
      showCopyErrorSnackBar(context);
    }
  }

  String _signupLink(Invite invite) =>
      '${Uri.base.origin}/register?invite=${Uri.encodeQueryComponent(invite.code)}';

  @override
  Widget build(BuildContext context) {
    return SettingsPage(
      title: 'Users & invites',
      isLoading: _isLoading,
      error: _error,
      errorTitle: 'Could not load users',
      onRetry: _load,
      onRefresh: _load,
      children: [
        SettingsSection(
          title: 'Pending invites',
          action: FilledButton.tonalIcon(
            onPressed: _creatingInvite ? null : _createInvite,
            icon: const Icon(Icons.add, size: AppIconSizes.md),
            label: const Text('New invite'),
          ),
          children: _invites.isEmpty
              ? [
                  const ListTile(
                    leading: Icon(
                      Icons.mail_outline,
                      color: AppColors.textTertiary,
                    ),
                    title: Text(
                      'No pending invites',
                      style: TextStyle(color: AppColors.textTertiary),
                    ),
                  ),
                ]
              : [for (final invite in _invites) _buildInviteTile(invite)],
        ),
        SettingsSection(
          title: 'Users',
          children: [for (final user in _users) _buildUserTile(user)],
        ),
      ],
    );
  }

  Widget _buildInviteTile(Invite invite) {
    return ListTile(
      leading: const Icon(
        Icons.vpn_key_outlined,
        color: AppColors.textSecondary,
      ),
      title: SelectableText(
        invite.code,
        style: const TextStyle(
          fontFamily: 'monospace',
          letterSpacing: 1,
          fontWeight: FontWeight.w500,
          color: AppColors.textPrimary,
        ),
      ),
      subtitle: Text(
        '${invite.plan.label} · expires ${formatRelativeDateWithTime(invite.expiresAt)}',
        style: const TextStyle(color: AppColors.textSecondary, fontSize: 12),
      ),
      trailing: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          IconButton(
            tooltip: 'Copy code',
            icon: const Icon(Icons.copy, color: AppColors.textSecondary),
            onPressed: () => _copy(invite.code, 'Code'),
          ),
          IconButton(
            tooltip: 'Copy signup link',
            icon: const Icon(Icons.link, color: AppColors.textSecondary),
            onPressed: () => _copy(_signupLink(invite), 'Signup link'),
          ),
          IconButton(
            tooltip: 'Revoke',
            icon: const Icon(Icons.block, color: AppColors.error),
            onPressed: () => _revokeInvite(invite),
          ),
        ],
      ),
    );
  }

  Widget _buildUserTile(AdminUser user) {
    return ListTile(
      leading: Icon(
        user.isAdmin
            ? Icons.admin_panel_settings_outlined
            : Icons.person_outline,
        color: AppColors.textSecondary,
      ),
      title: Text(
        user.username,
        style: const TextStyle(
          color: AppColors.textPrimary,
          fontWeight: FontWeight.w500,
        ),
      ),
      subtitle: user.isAdmin
          ? const Text(
              'Admin · always Premium',
              style: TextStyle(color: AppColors.textSecondary, fontSize: 12),
            )
          : null,
      trailing: PlanSelector(
        value: user.isAdmin ? Plan.premium : user.plan,
        onChanged: user.isAdmin || _updating.contains(user.id)
            ? null
            : (plan) => _setPlan(user, plan),
      ),
    );
  }
}

/// Asks which Plan the invited account gets; Free unless the admin picks Premium.
class _NewInviteDialog extends StatefulWidget {
  const _NewInviteDialog();

  @override
  State<_NewInviteDialog> createState() => _NewInviteDialogState();
}

class _NewInviteDialogState extends State<_NewInviteDialog> {
  Plan _plan = Plan.free;

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('New invite'),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            'The invited account starts on this Plan:',
            style: TextStyle(color: AppColors.textSecondary),
          ),
          const SizedBox(height: AppSpacing.md),
          PlanSelector(
            value: _plan,
            onChanged: (plan) => setState(() => _plan = plan),
          ),
          const SizedBox(height: AppSpacing.md),
          const Text(
            'The code works once, until it expires.',
            style: TextStyle(color: AppColors.textTertiary, fontSize: 12),
          ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancel'),
        ),
        ElevatedButton(
          onPressed: () => Navigator.pop(context, _plan),
          child: const Text('Create'),
        ),
      ],
    );
  }
}
