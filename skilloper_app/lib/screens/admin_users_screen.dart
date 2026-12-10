import 'package:material_ui/material_ui.dart';

import '../models/admin_user.dart';
import '../services/api_service.dart';
import '../theme/app_colors.dart';
import '../utils/date_formatter.dart';
import '../utils/snackbar_helper.dart';

/// Admin-only list of users with a switch for generation access.
class AdminUsersScreen extends StatefulWidget {
  const AdminUsersScreen({super.key});

  @override
  State<AdminUsersScreen> createState() => _AdminUsersScreenState();
}

class _AdminUsersScreenState extends State<AdminUsersScreen> {
  final ApiService _apiService = ApiService();
  List<AdminUser> _users = [];
  final Set<int> _updating = {};
  bool _isLoading = true;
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
      if (mounted) setState(() => _users = users);
    } on Exception catch (e) {
      if (mounted) setState(() => _error = formatErrorMessage(e.toString()));
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  Future<void> _setCanGenerate(AdminUser user, bool value) async {
    setState(() => _updating.add(user.id));
    try {
      final updated = await _apiService.setCanGenerate(user.id, value);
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

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Users')),
      body: _buildBody(),
    );
  }

  Widget _buildBody() {
    if (_isLoading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(_error!, style: const TextStyle(color: AppColors.error)),
            const SizedBox(height: 12),
            OutlinedButton(onPressed: _load, child: const Text('Retry')),
          ],
        ),
      );
    }
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView.separated(
        itemCount: _users.length,
        separatorBuilder: (_, _) => const Divider(height: 1),
        itemBuilder: (context, index) {
          final user = _users[index];
          return SwitchListTile(
            title: Text(user.username),
            subtitle: Text(
              user.isAdmin
                  ? 'Admin · can always generate'
                  : user.canGenerate
                  ? 'Can generate quizzes'
                  : 'No generation access',
            ),
            secondary: Icon(
              user.isAdmin ? Icons.admin_panel_settings : Icons.person_outline,
            ),
            value: user.canGenerate,
            onChanged: user.isAdmin || _updating.contains(user.id)
                ? null
                : (v) => _setCanGenerate(user, v),
          );
        },
      ),
    );
  }
}
