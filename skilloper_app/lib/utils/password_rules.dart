import 'dart:convert';

/// Shown under new-password fields. The server also refuses common passwords.
const passwordHint = '15 or more characters';

const _minPasswordBytes = 15;
const _maxPasswordBytes = 72;

/// Checks a new password's length in bytes, as the server counts it.
String? validateNewPassword(String? value) {
  if (value == null || value.isEmpty) {
    return 'Please enter a password';
  }
  final bytes = utf8.encode(value).length;
  if (bytes < _minPasswordBytes) {
    return 'Password must be at least 15 characters long';
  }
  if (bytes > _maxPasswordBytes) {
    return 'Password must be at most 72 characters long';
  }
  return null;
}
