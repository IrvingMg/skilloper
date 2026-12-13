import 'package:material_ui/material_ui.dart';

enum CredentialFieldType {
  username,

  /// Carries the signed-in user's username, out of sight, so password
  /// managers know which saved login to fill or update.
  hiddenUsername,
  currentPassword,
  newPassword,
  confirmPassword,
}

/// One field of a credential form. The type decides how the field behaves;
/// [label] and [hint] only change what it shows.
class CredentialField {
  final CredentialFieldType type;
  final TextEditingController? controller;
  final String? value;
  final String? label;
  final String? hint;

  const CredentialField.username(TextEditingController this.controller)
    : type = CredentialFieldType.username,
      value = null,
      label = null,
      hint = null;

  const CredentialField.hiddenUsername(String this.value)
    : type = CredentialFieldType.hiddenUsername,
      controller = null,
      label = null,
      hint = null;

  const CredentialField.currentPassword(
    TextEditingController this.controller, {
    this.label,
  }) : type = CredentialFieldType.currentPassword,
       value = null,
       hint = null;

  const CredentialField.newPassword(
    TextEditingController this.controller, {
    this.label,
    this.hint,
  }) : type = CredentialFieldType.newPassword,
       value = null;

  const CredentialField.confirmPassword(
    TextEditingController this.controller, {
    this.label,
  }) : type = CredentialFieldType.confirmPassword,
       value = null,
       hint = null;

  bool get isVisible => type != CredentialFieldType.hiddenUsername;
}

/// Lets a Flutter button submit an `HtmlCredentialFields` form as the browser
/// would, so password managers see the submission and offer to save.
class CredentialFormController {
  /// Set by the form while it is shown.
  VoidCallback? submitter;

  void submit() => submitter?.call();
}
