import 'package:flutter/services.dart' show TextInput;
import 'package:material_ui/material_ui.dart';

import '../services/auth_service.dart';
import '../theme/app_colors.dart';
import '../utils/snackbar_helper.dart';
import '../widgets/credential_dialog.dart';
import '../widgets/settings_section.dart';
import 'admin_users_screen.dart';
import 'generation_preferences_screen.dart';
import 'server_settings_screen.dart';

class ProfileScreen extends StatefulWidget {
  final VoidCallback onLogout;

  const ProfileScreen({required this.onLogout, super.key});

  @override
  State<ProfileScreen> createState() => _ProfileScreenState();
}

class _ProfileScreenState extends State<ProfileScreen> {
  final _authService = AuthService();

  @override
  Widget build(BuildContext context) {
    final user = _authService.currentUser;

    return Scaffold(
      backgroundColor: AppColors.surfaceWhite,
      body: SafeArea(
        child: LayoutBuilder(
          builder: (context, constraints) => SingleChildScrollView(
            child: ConstrainedBox(
              constraints: BoxConstraints(minHeight: constraints.maxHeight),
              child: IntrinsicHeight(child: _buildContent(context, user)),
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildContent(BuildContext context, User? user) {
    return Padding(
      padding: const EdgeInsets.all(24),
      child: Column(
        children: [
          const SizedBox(height: 32),
          const CircleAvatar(
            radius: 48,
            backgroundColor: AppColors.primaryContainer,
            child: Icon(
              Icons.person,
              size: 48,
              color: AppColors.onPrimaryContainer,
            ),
          ),
          const SizedBox(height: 16),
          Text(
            user?.username ?? 'Unknown',
            style: Theme.of(context).textTheme.headlineSmall?.copyWith(
              fontWeight: FontWeight.bold,
              color: AppColors.textPrimary,
            ),
          ),
          const SizedBox(height: 4),
          if (user != null)
            Text(
              'Member since ${_formatDate(user.createdAt)}',
              style: Theme.of(
                context,
              ).textTheme.bodyMedium?.copyWith(color: AppColors.textSecondary),
            ),
          const SizedBox(height: 32),
          SettingsSection(
            title: 'Generation',
            children: [
              _buildOptionTile(
                icon: Icons.auto_awesome_outlined,
                title: 'Generation preferences',
                subtitle: 'Your instructions and what your ratings teach',
                blockedNote: user?.generationBlockedNote,
                onTap: () => _open(const GenerationPreferencesScreen()),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.pageSpacing),
          SettingsSection(
            title: 'Account',
            children: [
              _buildOptionTile(
                icon: Icons.lock_outline,
                title: 'Change Password',
                onTap: () => _showChangePasswordDialog(context),
              ),
              _buildOptionTile(
                icon: Icons.history,
                title: 'Reset Quiz History',
                subtitle: 'Clear all your quiz attempts',
                onTap: () => _showResetHistoryDialog(context),
              ),
              if (!(user?.isAdmin ?? false))
                _buildOptionTile(
                  icon: Icons.delete_forever,
                  title: 'Delete Account',
                  subtitle: 'Permanently remove your account',
                  iconColor: AppColors.error,
                  textColor: AppColors.error,
                  onTap: () => _showDeleteAccountDialog(context),
                ),
            ],
          ),
          if (user?.isAdmin ?? false) ...[
            const SizedBox(height: AppSpacing.pageSpacing),
            SettingsSection(
              title: 'Admin',
              children: [
                _buildOptionTile(
                  icon: Icons.group_outlined,
                  title: 'Users & invites',
                  subtitle: 'Manage Plans and invites',
                  onTap: () => _open(const AdminUsersScreen()),
                ),
                _buildOptionTile(
                  icon: Icons.tune,
                  title: 'Server settings',
                  subtitle: 'Model, Quota, Generation limits and sign-up',
                  onTap: () => _open(const ServerSettingsScreen()),
                ),
              ],
            ),
          ],
          const SizedBox(height: 32),
          const Spacer(),
          SizedBox(
            width: double.infinity,
            child: OutlinedButton.icon(
              onPressed: () => _confirmLogout(context),
              icon: const Icon(Icons.logout),
              label: const Text('Log Out'),
              style: OutlinedButton.styleFrom(
                foregroundColor: AppColors.error,
                side: const BorderSide(color: AppColors.error),
                padding: const EdgeInsets.symmetric(vertical: 16),
              ),
            ),
          ),
          const SizedBox(height: 24),
        ],
      ),
    );
  }

  void _open(Widget screen) {
    Navigator.push(context, MaterialPageRoute<void>(builder: (_) => screen));
  }

  Widget _buildOptionTile({
    required IconData icon,
    required String title,
    String? subtitle,
    Color? iconColor,
    Color? textColor,
    VoidCallback? onTap,
    String? blockedNote,
  }) {
    final blocked = blockedNote != null;
    return ListTile(
      enabled: !blocked,
      leading: Icon(icon, color: iconColor ?? AppColors.textSecondary),
      title: Text(
        title,
        style: TextStyle(
          color: blocked
              ? AppColors.textSecondary
              : textColor ?? AppColors.textPrimary,
          fontWeight: FontWeight.w500,
        ),
      ),
      subtitle: blocked || subtitle != null
          ? Text(
              blockedNote ?? subtitle!,
              style: TextStyle(
                color:
                    textColor?.withValues(alpha: 0.7) ??
                    AppColors.textSecondary,
                fontSize: 12,
              ),
            )
          : null,
      trailing: Icon(
        blocked ? Icons.lock_outline : Icons.chevron_right,
        color: textColor ?? AppColors.textSecondary,
      ),
      onTap: blocked ? null : onTap,
    );
  }

  String _formatDate(DateTime date) {
    final months = [
      'Jan',
      'Feb',
      'Mar',
      'Apr',
      'May',
      'Jun',
      'Jul',
      'Aug',
      'Sep',
      'Oct',
      'Nov',
      'Dec',
    ];
    return '${months[date.month - 1]} ${date.year}';
  }

  String get _username => _authService.currentUser?.username ?? '';

  Future<void> _showChangePasswordDialog(BuildContext context) async {
    final changed = await showDialog<bool>(
      context: context,
      builder: (_) => CredentialDialog<bool>(
        title: const Text('Change Password'),
        username: _username,
        changesPassword: true,
        submitLabel: 'Update',
        onSubmit: (password, newPassword) async {
          await _authService.updatePassword(password, newPassword);
          TextInput.finishAutofillContext();
          return true;
        },
      ),
    );
    if ((changed ?? false) && context.mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
        buildStyledSnackBar(
          message: 'Password updated successfully',
          type: SnackBarType.success,
        ),
      );
    }
  }

  Future<void> _showResetHistoryDialog(BuildContext context) async {
    final deletedCount = await showDialog<int>(
      context: context,
      builder: (_) => CredentialDialog<int>(
        title: const Text('Reset Quiz History'),
        message: const Text(
          'This will permanently delete all your quiz attempts and results. This action cannot be undone.',
          style: TextStyle(color: AppColors.textSecondary),
        ),
        username: _username,
        submitLabel: 'Reset History',
        destructive: true,
        onSubmit: (password, _) => _authService.resetHistory(password),
      ),
    );
    if (deletedCount != null && context.mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
        buildStyledSnackBar(
          message:
              'Cleared $deletedCount quiz attempt${deletedCount == 1 ? '' : 's'}',
          type: SnackBarType.success,
        ),
      );
    }
  }

  Future<void> _showDeleteAccountDialog(BuildContext context) async {
    final deleted = await showDialog<bool>(
      context: context,
      builder: (_) => CredentialDialog<bool>(
        title: const Row(
          children: [
            Icon(Icons.warning, color: AppColors.error),
            SizedBox(width: 8),
            Flexible(child: Text('Delete Account')),
          ],
        ),
        message: const Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              'This will permanently delete your account and all associated data including:',
              style: TextStyle(color: AppColors.textSecondary),
            ),
            SizedBox(height: 8),
            Text(
              '  - Your profile\n  - All quizzes you created\n  - All quiz history and results',
              style: TextStyle(color: AppColors.textSecondary),
            ),
            SizedBox(height: 8),
            Text(
              'This action cannot be undone.',
              style: TextStyle(
                color: AppColors.error,
                fontWeight: FontWeight.w500,
              ),
            ),
          ],
        ),
        username: _username,
        submitLabel: 'Delete Account',
        destructive: true,
        onSubmit: (password, _) async {
          await _authService.deleteAccount(password);
          return true;
        },
      ),
    );
    if ((deleted ?? false) && mounted) widget.onLogout();
  }

  Future<void> _confirmLogout(BuildContext context) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Log Out'),
        content: const Text('Are you sure you want to log out?'),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: const Text(
              'Log Out',
              style: TextStyle(color: AppColors.error),
            ),
          ),
        ],
      ),
    );

    if ((confirmed ?? false) && mounted) {
      await _authService.logout();
      if (mounted) {
        widget.onLogout();
      }
    }
  }
}
