import 'plan.dart';

class AdminUser {
  final int id;
  final String username;
  final bool isAdmin;
  final Plan plan;

  const AdminUser({
    required this.id,
    required this.username,
    required this.isAdmin,
    required this.plan,
  });

  factory AdminUser.fromJson(Map<String, dynamic> json) {
    return AdminUser(
      id: json['id'] as int,
      username: json['username'] as String,
      isAdmin: json['is_admin'] as bool? ?? false,
      plan: Plan.fromJson(json['plan']),
    );
  }
}
