class AdminUser {
  final int id;
  final String username;
  final bool isAdmin;
  final bool canGenerate;

  const AdminUser({
    required this.id,
    required this.username,
    required this.isAdmin,
    required this.canGenerate,
  });

  factory AdminUser.fromJson(Map<String, dynamic> json) {
    return AdminUser(
      id: json['id'] as int,
      username: json['username'] as String,
      isAdmin: json['is_admin'] as bool? ?? false,
      canGenerate: json['can_generate'] as bool? ?? false,
    );
  }
}
