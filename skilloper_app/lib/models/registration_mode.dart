/// Whether signup needs an Invite, is open to anyone or is closed, as the server allows.
enum RegistrationMode {
  invite,
  open,
  closed;

  /// Unknown values read as [invite], the server's default.
  static RegistrationMode fromJson(Object? value) => RegistrationMode.values
      .firstWhere((m) => m.name == value, orElse: () => invite);
}
