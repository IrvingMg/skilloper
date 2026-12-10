import 'package:material_ui/material_ui.dart';

import '../models/admin_user.dart';
import '../models/plan.dart';
import '../services/api_service.dart';
import '../theme/app_colors.dart';
import '../utils/date_formatter.dart';
import '../utils/snackbar_helper.dart';

/// Admin-only list of users with a control for each user's Plan.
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
          return ListTile(
            title: Text(user.username),
            subtitle: Text(
              user.isAdmin ? 'Admin · always Premium' : user.plan.label,
            ),
            leading: Icon(
              user.isAdmin ? Icons.admin_panel_settings : Icons.person_outline,
            ),
            trailing: user.isAdmin
                ? null
                : DropdownButton<Plan>(
                    value: user.plan,
                    underline: const SizedBox.shrink(),
                    items: [
                      for (final plan in Plan.values)
                        DropdownMenuItem(value: plan, child: Text(plan.label)),
                    ],
                    onChanged: _updating.contains(user.id)
                        ? null
                        : (plan) {
                            if (plan != null && plan != user.plan) {
                              _setPlan(user, plan);
                            }
                          },
                  ),
          );
        },
      ),
    );
  }
}
