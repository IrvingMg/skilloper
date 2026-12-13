import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/services.dart' show TextInput;
import 'package:flutter_svg/flutter_svg.dart';
import 'package:material_ui/material_ui.dart';

import '../models/registration_mode.dart';
import '../services/auth_service.dart';
import '../theme/app_colors.dart';
import '../theme/app_icons.dart';
import '../utils/error_messages.dart';
import '../utils/password_rules.dart';
import '../widgets/html_credential_fields.dart';

String? _validateUsername(String? value) {
  if (value == null || value.trim().isEmpty) {
    return 'Please enter a username';
  }
  if (value.trim().length < 6) {
    return 'Username must be at least 6 characters long';
  }
  if (value.trim().length > 30) {
    return 'Username cannot exceed 30 characters';
  }
  if (!RegExp(r'^[a-zA-Z0-9_]+$').hasMatch(value.trim())) {
    return 'Only letters, numbers, and underscores are allowed';
  }
  return null;
}

class RegisterScreen extends StatefulWidget {
  final VoidCallback onRegisterSuccess;
  final RegistrationMode registrationMode;

  /// Filled in from a signup link.
  final String? initialInviteCode;

  const RegisterScreen({
    required this.onRegisterSuccess,
    this.registrationMode = RegistrationMode.invite,
    this.initialInviteCode,
    super.key,
  });

  @override
  State<RegisterScreen> createState() => _RegisterScreenState();
}

class _RegisterScreenState extends State<RegisterScreen> {
  final _formKey = GlobalKey<FormState>();
  final _usernameController = TextEditingController();
  final _passwordController = TextEditingController();
  final _confirmPasswordController = TextEditingController();
  late final _inviteController = TextEditingController(
    text: widget.initialInviteCode,
  );
  final _authService = AuthService();
  final _webForm = CredentialFormController();

  bool get _needsInvite => widget.registrationMode == RegistrationMode.invite;

  bool _isLoading = false;
  String? _errorMessage;
  bool _obscurePassword = true;
  bool _obscureConfirmPassword = true;

  @override
  void dispose() {
    _usernameController.dispose();
    _passwordController.dispose();
    _confirmPasswordController.dispose();
    _inviteController.dispose();
    super.dispose();
  }

  String? _validateConfirmPassword(String? value) {
    if (value == null || value.isEmpty) {
      return 'Please confirm your password';
    }
    if (value != _passwordController.text) {
      return "Passwords don't match";
    }
    return null;
  }

  Future<void> _register() async {
    if (_isLoading) return;
    if (_formKey.currentState?.validate() != true) return;
    if (kIsWeb) {
      // The web fields are plain HTML, outside the Form, so check them here.
      final error =
          _validateUsername(_usernameController.text) ??
          validateNewPassword(_passwordController.text) ??
          _validateConfirmPassword(_confirmPasswordController.text);
      if (error != null) {
        setState(() => _errorMessage = error);
        return;
      }
    }

    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });

    try {
      await _authService.register(
        _usernameController.text.trim(),
        _passwordController.text,
        inviteCode: _needsInvite ? _inviteController.text.trim() : null,
      );
      TextInput.finishAutofillContext();
      if (mounted) {
        Navigator.of(context).pop();
      }
      widget.onRegisterSuccess();
    } on AuthException catch (e) {
      setState(() {
        _errorMessage = friendlyAuthError(e);
      });
    } on Object {
      setState(() {
        _errorMessage = 'An unexpected error occurred. Please try again.';
      });
    } finally {
      if (mounted) {
        setState(() {
          _isLoading = false;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.surfaceWhite,
      appBar: AppBar(
        backgroundColor: Colors.transparent,
        elevation: 0,
        leading: IconButton(
          icon: const Icon(Icons.arrow_back),
          onPressed: () => Navigator.of(context).pop(),
        ),
      ),
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: Center(
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 400),
                child: Form(
                  key: _formKey,
                  child: AutofillGroup(
                    child: Column(
                      mainAxisAlignment: MainAxisAlignment.center,
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        Center(
                          child: SvgPicture.asset(
                            'assets/images/logo.svg',
                            width: AppIconSizes.authLogo,
                            height: AppIconSizes.authLogo,
                          ),
                        ),
                        const SizedBox(height: 24),
                        Text(
                          'Create Account',
                          style: Theme.of(context).textTheme.headlineMedium
                              ?.copyWith(
                                fontWeight: FontWeight.bold,
                                color: AppColors.textPrimary,
                              ),
                          textAlign: TextAlign.center,
                        ),
                        const SizedBox(height: 8),
                        Text(
                          'Start your learning journey',
                          style: Theme.of(context).textTheme.bodyLarge
                              ?.copyWith(color: AppColors.textSecondary),
                          textAlign: TextAlign.center,
                        ),
                        const SizedBox(height: 32),
                        if (_errorMessage != null) ...[
                          Container(
                            padding: const EdgeInsets.all(12),
                            decoration: BoxDecoration(
                              color: AppColors.errorContainer,
                              borderRadius: BorderRadius.circular(8),
                            ),
                            child: Text(
                              _errorMessage!,
                              style: const TextStyle(
                                color: AppColors.onErrorContainer,
                              ),
                              textAlign: TextAlign.center,
                            ),
                          ),
                          const SizedBox(height: 16),
                        ],
                        if (_needsInvite) ...[
                          TextFormField(
                            controller: _inviteController,
                            decoration: const InputDecoration(
                              labelText: 'Invite code',
                              prefixIcon: Icon(Icons.vpn_key_outlined),
                              helperText:
                                  'Signup is by invite. Ask an admin for a code.',
                            ),
                            textInputAction: TextInputAction.next,
                            autocorrect: false,
                            textCapitalization: TextCapitalization.characters,
                            validator: (value) =>
                                value == null || value.trim().isEmpty
                                ? 'Please enter your invite code'
                                : null,
                          ),
                          const SizedBox(height: 16),
                        ],
                        if (kIsWeb)
                          HtmlCredentialFields(
                            fields: [
                              CredentialField.username(_usernameController),
                              CredentialField.newPassword(
                                _passwordController,
                                hint: passwordHint,
                              ),
                              CredentialField.confirmPassword(
                                _confirmPasswordController,
                              ),
                            ],
                            onSubmit: _register,
                            controller: _webForm,
                          )
                        else ...[
                          TextFormField(
                            controller: _usernameController,
                            decoration: const InputDecoration(
                              labelText: 'Username',
                              prefixIcon: Icon(Icons.person_outline),
                            ),
                            autofillHints: const [AutofillHints.newUsername],
                            textInputAction: TextInputAction.next,
                            autocorrect: false,
                            validator: _validateUsername,
                          ),
                          const SizedBox(height: 16),
                          TextFormField(
                            controller: _passwordController,
                            decoration: InputDecoration(
                              labelText: 'Password',
                              prefixIcon: const Icon(Icons.lock_outline),
                              helperText: passwordHint,
                              suffixIcon: ExcludeFocus(
                                child: IconButton(
                                  icon: Icon(
                                    _obscurePassword
                                        ? Icons.visibility
                                        : Icons.visibility_off,
                                  ),
                                  onPressed: () {
                                    setState(() {
                                      _obscurePassword = !_obscurePassword;
                                    });
                                  },
                                ),
                              ),
                            ),
                            autofillHints: const [AutofillHints.newPassword],
                            obscureText: _obscurePassword,
                            textInputAction: TextInputAction.next,
                            validator: validateNewPassword,
                          ),
                          const SizedBox(height: 16),
                          TextFormField(
                            controller: _confirmPasswordController,
                            decoration: InputDecoration(
                              labelText: 'Confirm Password',
                              prefixIcon: const Icon(Icons.lock_outline),
                              suffixIcon: ExcludeFocus(
                                child: IconButton(
                                  icon: Icon(
                                    _obscureConfirmPassword
                                        ? Icons.visibility
                                        : Icons.visibility_off,
                                  ),
                                  onPressed: () {
                                    setState(() {
                                      _obscureConfirmPassword =
                                          !_obscureConfirmPassword;
                                    });
                                  },
                                ),
                              ),
                            ),
                            autofillHints: const [AutofillHints.newPassword],
                            obscureText: _obscureConfirmPassword,
                            textInputAction: TextInputAction.done,
                            onFieldSubmitted: (_) => _register(),
                            validator: _validateConfirmPassword,
                          ),
                        ],
                        const SizedBox(height: 24),
                        FilledButton(
                          onPressed: _isLoading
                              ? null
                              : kIsWeb
                              ? _webForm.submit
                              : _register,
                          child: _isLoading
                              ? const SizedBox(
                                  width: 20,
                                  height: 20,
                                  child: CircularProgressIndicator(
                                    strokeWidth: 2,
                                    color: Colors.white,
                                  ),
                                )
                              : const Text('Create Account'),
                        ),
                        const SizedBox(height: 16),
                        TextButton(
                          onPressed: _isLoading
                              ? null
                              : () => Navigator.of(context).pop(),
                          child: const Text('Already have an account? Sign in'),
                        ),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
