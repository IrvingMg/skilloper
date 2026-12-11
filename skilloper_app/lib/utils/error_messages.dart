import '../services/auth_service.dart';
import 'password_rules.dart';

/// Converts AuthException to user-friendly error messages.
/// Maps known error codes to friendly messages and capitalizes unknown ones.
String friendlyAuthError(AuthException e) {
  switch (e.code) {
    // Login errors
    case 'INVALID_CREDENTIALS':
      return 'Incorrect username or password. Please try again.';
    case 'TOO_MANY_FAILED_LOGINS':
      return 'Too many failed attempts. Please try again in 15 minutes.';
    case 'UNAUTHORIZED':
      return 'Please log in to continue.';

    // Registration errors
    case 'USERNAME_TAKEN':
      return 'This username is already taken. Please choose another.';
    case 'INVALID_USERNAME':
      return 'Username must be 6-30 characters using only letters, numbers, and underscores.';
    case 'INVALID_PASSWORD':
      return 'Password must be $minPasswordBytes-$maxPasswordBytes characters long.';
    case 'COMMON_PASSWORD':
      return 'This password is too common. Please choose a less predictable one.';
    case 'INVALID_INVITE':
      return 'This invite code is not valid. It may have expired or been used already.';
    case 'REGISTRATION_CLOSED':
      return 'Signup is closed.';

    // Generic errors
    case 'REQUEST_FAILED':
      return 'Something went wrong. Please try again.';

    default:
      // Capitalize first letter of original message
      final msg = e.message;
      return msg.isEmpty ? msg : '${msg[0].toUpperCase()}${msg.substring(1)}';
  }
}
