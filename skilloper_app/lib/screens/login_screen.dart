import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/services.dart' show TextInput;
import 'package:flutter_svg/flutter_svg.dart';
import 'package:material_ui/material_ui.dart';

import '../models/registration_mode.dart';
import '../services/auth_service.dart';
import '../theme/app_colors.dart';
import '../theme/app_icons.dart';
import '../utils/error_messages.dart';
import '../widgets/html_credential_fields.dart';
import 'register_screen.dart';

String? _validateUsername(String? value) {
  if (value == null || value.trim().isEmpty) {
    return 'Please enter your username';
  }
  if (value.trim().length < 6) {
    return 'Username must be at least 6 characters';
  }
  return null;
}

String? _validatePassword(String? value) {
  if (value == null || value.isEmpty) {
    return 'Please enter your password';
  }
  return null;
}

class LoginScreen extends StatefulWidget {
  final VoidCallback onLoginSuccess;

  const LoginScreen({required this.onLoginSuccess, super.key});

  @override
  State<LoginScreen> createState() => _LoginScreenState();
}

class _LoginScreenState extends State<LoginScreen> {
  final _formKey = GlobalKey<FormState>();
  final _usernameController = TextEditingController();
  final _passwordController = TextEditingController();
  final _authService = AuthService();
  final _webForm = CredentialFormController();

  bool _isLoading = false;
  String? _errorMessage;
  bool _obscurePassword = true;
  RegistrationMode _registrationMode = RegistrationMode.invite;

  @override
  void initState() {
    super.initState();
    _loadRegistrationMode();
    // A signup link (/register?invite=CODE) opens the register screen with the code filled in.
    final invite = kIsWeb ? Uri.base.queryParameters['invite'] : null;
    if (invite != null && invite.isNotEmpty) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) _navigateToRegister(inviteCode: invite);
      });
    }
  }

  Future<void> _loadRegistrationMode() async {
    final mode = await _authService.registrationMode();
    if (mounted) setState(() => _registrationMode = mode);
  }

  @override
  void dispose() {
    _usernameController.dispose();
    _passwordController.dispose();
    super.dispose();
  }

  Future<void> _login() async {
    if (_isLoading) return;
    if (kIsWeb) {
      // The web fields are plain HTML, outside the Form, so check them here.
      final error =
          _validateUsername(_usernameController.text) ??
          _validatePassword(_passwordController.text);
      if (error != null) {
        setState(() => _errorMessage = error);
        return;
      }
    } else if (_formKey.currentState?.validate() != true) {
      return;
    }

    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });

    try {
      await _authService.login(
        _usernameController.text.trim(),
        _passwordController.text,
      );
      TextInput.finishAutofillContext();
      widget.onLoginSuccess();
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

  void _navigateToRegister({String? inviteCode}) {
    Navigator.of(context)
        .push(
          MaterialPageRoute<void>(
            builder: (context) => RegisterScreen(
              onRegisterSuccess: widget.onLoginSuccess,
              registrationMode: _registrationMode,
              initialInviteCode: inviteCode,
            ),
          ),
        )
        .then((_) {
          if (mounted && _errorMessage != null) {
            setState(() {
              _errorMessage = null;
            });
          }
        });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.surfaceWhite,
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
                          'Welcome to Skilloper',
                          style: Theme.of(context).textTheme.headlineMedium
                              ?.copyWith(
                                fontWeight: FontWeight.bold,
                                color: AppColors.textPrimary,
                              ),
                          textAlign: TextAlign.center,
                        ),
                        const SizedBox(height: 8),
                        Text(
                          'Sign in to continue',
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
                        if (kIsWeb)
                          HtmlCredentialFields(
                            fields: [
                              CredentialField.username(_usernameController),
                              CredentialField.currentPassword(
                                _passwordController,
                              ),
                            ],
                            onSubmit: _login,
                            controller: _webForm,
                          )
                        else ...[
                          TextFormField(
                            controller: _usernameController,
                            decoration: const InputDecoration(
                              labelText: 'Username',
                              prefixIcon: Icon(Icons.person_outline),
                            ),
                            autofillHints: const [AutofillHints.username],
                            textInputAction: TextInputAction.next,
                            autocorrect: false,
                            maxLength: 30,
                            buildCounter:
                                (
                                  context, {
                                  required currentLength,
                                  required isFocused,
                                  maxLength,
                                }) => null,
                            validator: _validateUsername,
                          ),
                          const SizedBox(height: 16),
                          TextFormField(
                            controller: _passwordController,
                            decoration: InputDecoration(
                              labelText: 'Password',
                              prefixIcon: const Icon(Icons.lock_outline),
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
                            autofillHints: const [AutofillHints.password],
                            obscureText: _obscurePassword,
                            textInputAction: TextInputAction.done,
                            maxLength: 72,
                            buildCounter:
                                (
                                  context, {
                                  required currentLength,
                                  required isFocused,
                                  maxLength,
                                }) => null,
                            onFieldSubmitted: (_) => _login(),
                            validator: _validatePassword,
                          ),
                        ],
                        const SizedBox(height: 24),
                        FilledButton(
                          onPressed: _isLoading
                              ? null
                              : kIsWeb
                              ? _webForm.submit
                              : _login,
                          child: _isLoading
                              ? const SizedBox(
                                  width: 20,
                                  height: 20,
                                  child: CircularProgressIndicator(
                                    strokeWidth: 2,
                                    color: Colors.white,
                                  ),
                                )
                              : const Text('Sign In'),
                        ),
                        if (_registrationMode != RegistrationMode.closed) ...[
                          const SizedBox(height: 16),
                          TextButton(
                            onPressed: _isLoading ? null : _navigateToRegister,
                            child: const Text(
                              "Don't have an account? Create one",
                            ),
                          ),
                        ],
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
