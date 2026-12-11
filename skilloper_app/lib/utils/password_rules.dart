import 'dart:convert';

/// Shown under new-password fields. The server also refuses common passwords.
const passwordHint = '$minPasswordBytes or more characters';

const minPasswordBytes = 15;
const maxPasswordBytes = 72;

/// Checks a new password's length in bytes, as the server counts it.
String? validateNewPassword(String? value) {
  if (value == null || value.isEmpty) {
    return 'Please enter a password';
  }
  final bytes = utf8.encode(value).length;
  if (bytes < minPasswordBytes) {
    return 'Password must be at least $minPasswordBytes characters long';
  }
  if (bytes > maxPasswordBytes) {
    return 'Password must be at most $maxPasswordBytes characters long';
  }
  return null;
}
