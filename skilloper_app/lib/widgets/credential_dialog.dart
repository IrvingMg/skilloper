import 'dart:math';

import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:material_ui/material_ui.dart';

import '../services/auth_service.dart';
import '../theme/app_colors.dart';
import '../utils/error_messages.dart';
import '../utils/password_rules.dart';
import 'html_credential_fields.dart';

/// A dialog that asks for the user's password, and with [changesPassword] a
/// new one, then runs [onSubmit] and closes with its result. Errors from
/// [onSubmit] keep the dialog open.
class CredentialDialog<T> extends StatefulWidget {
  final Widget title;
  final Widget? message;
  final String username;
  final bool changesPassword;
  final String submitLabel;
  final bool destructive;
  final Future<T> Function(String password, String newPassword) onSubmit;

  const CredentialDialog({
    required this.title,
    required this.username,
    required this.submitLabel,
    required this.onSubmit,
    this.message,
    this.changesPassword = false,
    this.destructive = false,
    super.key,
  });

  @override
  State<CredentialDialog<T>> createState() => _CredentialDialogState<T>();
}

class _CredentialDialogState<T> extends State<CredentialDialog<T>> {
  final _formKey = GlobalKey<FormState>();
  final _passwordController = TextEditingController();
  final _newPasswordController = TextEditingController();
  final _confirmPasswordController = TextEditingController();
  final _revealed = <CredentialFieldType>{};
  final _webForm = CredentialFormController();

  bool _submitting = false;
  String? _error;

  late final List<CredentialField> _fields = [
    CredentialField.hiddenUsername(widget.username),
    if (widget.changesPassword) ...[
      CredentialField.currentPassword(
        _passwordController,
        label: 'Current Password',
      ),
      CredentialField.newPassword(
        _newPasswordController,
        label: 'New Password',
        hint: passwordHint,
      ),
      CredentialField.confirmPassword(
        _confirmPasswordController,
        label: 'Confirm New Password',
      ),
    ] else
      CredentialField.currentPassword(_passwordController),
  ];

  late final List<CredentialField> _visibleFields = _fields
      .where((field) => field.isVisible)
      .toList();

  @override
  void dispose() {
    _passwordController.dispose();
    _newPasswordController.dispose();
    _confirmPasswordController.dispose();
    super.dispose();
  }

  String? _validate(CredentialFieldType type, String? value) {
    final empty = value == null || value.isEmpty;
    return switch (type) {
      CredentialFieldType.currentPassword when empty =>
        'Please enter your password',
      CredentialFieldType.newPassword => validateNewPassword(value),
      CredentialFieldType.confirmPassword when empty =>
        'Please confirm your password',
      CredentialFieldType.confirmPassword
          when value != _newPasswordController.text =>
        "Passwords don't match",
      _ => null,
    };
  }

  Future<void> _submit() async {
    if (_submitting) return;
    if (kIsWeb) {
      // The web fields are plain HTML, outside the Form, so check them here.
      final error = _visibleFields
          .map((field) => _validate(field.type, field.controller!.text))
          .nonNulls
          .firstOrNull;
      if (error != null) {
        setState(() => _error = error);
        return;
      }
    } else if (_formKey.currentState?.validate() != true) {
      return;
    }

    setState(() {
      _submitting = true;
      _error = null;
    });
    try {
      final result = await widget.onSubmit(
        _passwordController.text,
        _newPasswordController.text,
      );
      if (mounted) Navigator.of(context).pop(result);
    } on AuthException catch (e) {
      if (mounted) {
        setState(
          () => _error = e.code == 'INVALID_CREDENTIALS'
              ? 'Incorrect password. Please try again.'
              : friendlyAuthError(e),
        );
      }
    } on Object {
      if (mounted) {
        setState(
          () => _error = 'An unexpected error occurred. Please try again.',
        );
      }
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  Widget _flutterField(CredentialField field) {
    final last = field == _visibleFields.last;
    final obscure = !_revealed.contains(field.type);
    return TextFormField(
      controller: field.controller,
      decoration: InputDecoration(
        labelText: field.label ?? 'Password',
        prefixIcon: const Icon(Icons.lock_outline),
        helperText: field.hint,
        helperMaxLines: 2,
        suffixIcon: ExcludeFocus(
          child: IconButton(
            icon: Icon(obscure ? Icons.visibility : Icons.visibility_off),
            onPressed: () => setState(() {
              if (!_revealed.remove(field.type)) _revealed.add(field.type);
            }),
          ),
        ),
      ),
      autofillHints: [
        if (field.type == CredentialFieldType.currentPassword)
          AutofillHints.password
        else
          AutofillHints.newPassword,
      ],
      obscureText: obscure,
      textInputAction: last ? TextInputAction.done : TextInputAction.next,
      onFieldSubmitted: last ? (_) => _submit() : null,
      validator: (value) => _validate(field.type, value),
    );
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      canPop: !_submitting,
      child: AlertDialog(
        title: widget.title,
        content: SizedBox(
          width: min(400, MediaQuery.of(context).size.width * 0.85),
          child: SingleChildScrollView(
            child: Form(
              key: _formKey,
              child: AutofillGroup(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    if (widget.message case final message?) ...[
                      message,
                      const SizedBox(height: 16),
                    ],
                    if (kIsWeb)
                      HtmlCredentialFields(
                        fields: _fields,
                        onSubmit: _submit,
                        controller: _webForm,
                      )
                    else
                      for (final (index, field) in _visibleFields.indexed) ...[
                        if (index > 0) const SizedBox(height: 16),
                        _flutterField(field),
                      ],
                    if (_error case final error?) ...[
                      const SizedBox(height: 16),
                      Container(
                        padding: const EdgeInsets.all(12),
                        decoration: BoxDecoration(
                          color: AppColors.errorContainer,
                          borderRadius: BorderRadius.circular(8),
                        ),
                        child: Text(
                          error,
                          style: const TextStyle(
                            color: AppColors.onErrorContainer,
                          ),
                          textAlign: TextAlign.center,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
            ),
          ),
        ),
        actions: [
          TextButton(
            onPressed: _submitting ? null : () => Navigator.of(context).pop(),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: _submitting
                ? null
                : kIsWeb
                ? _webForm.submit
                : _submit,
            style: widget.destructive
                ? FilledButton.styleFrom(
                    backgroundColor: AppColors.error,
                    foregroundColor: Colors.white,
                  )
                : null,
            child: _submitting
                ? const SizedBox(
                    width: 20,
                    height: 20,
                    child: CircularProgressIndicator(
                      strokeWidth: 2,
                      color: Colors.white,
                    ),
                  )
                : Text(widget.submitLabel),
          ),
        ],
      ),
    );
  }
}
