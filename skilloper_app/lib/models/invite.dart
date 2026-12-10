import 'plan.dart';

/// A pending single-use code an admin gives someone so they can create an account.
class Invite {
  final int id;
  final String code;
  final Plan plan;
  final DateTime expiresAt;

  const Invite({
    required this.id,
    required this.code,
    required this.plan,
    required this.expiresAt,
  });

  factory Invite.fromJson(Map<String, dynamic> json) {
    return Invite(
      id: json['id'] as int,
      code: json['code'] as String,
      plan: Plan.fromJson(json['plan']),
      expiresAt: DateTime.parse(json['expires_at'] as String),
    );
  }
}
