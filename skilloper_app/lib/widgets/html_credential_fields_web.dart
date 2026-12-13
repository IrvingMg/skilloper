import 'dart:async';
import 'dart:js_interop';
import 'dart:ui_web' as ui_web;

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:web/web.dart' as web;

import '../utils/password_rules.dart';
import 'credential_field.dart';

/// Credential fields as a real HTML form, so password managers can fill
/// them. Flutter's own text fields exist in the DOM only while focused, which
/// Bitwarden and others cannot fill reliably.
///
/// [fields] are drawn in order. Enter in the last visible field, or
/// [controller]'s submit, submits the form as the browser would, so password
/// managers see it, and then [onSubmit] runs.
class HtmlCredentialFields extends StatefulWidget {
  final List<CredentialField> fields;
  final VoidCallback onSubmit;
  final CredentialFormController? controller;

  const HtmlCredentialFields({
    required this.fields,
    required this.onSubmit,
    this.controller,
    super.key,
  });

  @override
  State<HtmlCredentialFields> createState() => _HtmlCredentialFieldsState();
}

const _fieldHeight = 56.0;
const _fieldGap = 16.0;
const _hintHeight = 20.0;
const _styleId = 'sk-credential-style';

const _personIcon =
    'M12 5.9c1.16 0 2.1.94 2.1 2.1s-.94 2.1-2.1 2.1S9.9 9.16 9.9 8s.94-2.1 2.1-2.1m0 9c2.97 0 6.1 1.46 6.1 2.1v1.1H5.9V17c0-.64 3.13-2.1 6.1-2.1M12 4C9.79 4 8 5.79 8 8s1.79 4 4 4 4-1.79 4-4-1.79-4-4-4zm0 9c-2.67 0-8 1.34-8 4v3h16v-3c0-2.66-5.33-4-8-4z';
const _lockIcon =
    'M12 17c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2zm6-9h-1V6c0-2.76-2.24-5-5-5S7 3.24 7 6v2H6c-1.1 0-2 .9-2 2v10c0 1.1.9 2 2 2h12c1.1 0 2-.9 2-2V10c0-1.1-.9-2-2-2zM8.9 6c0-1.71 1.39-3.1 3.1-3.1s3.1 1.39 3.1 3.1v2H8.9V6zM18 20H6V10h12v10z';
const _visibilityIcon =
    'M12 4.5C7 4.5 2.73 7.61 1 12c1.73 4.39 6 7.5 11 7.5s9.27-3.11 11-7.5c-1.73-4.39-6-7.5-11-7.5zM12 17c-2.76 0-5-2.24-5-5s2.24-5 5-5 5 2.24 5 5-2.24 5-5 5zm0-8c-1.66 0-3 1.34-3 3s1.34 3 3 3 3-1.34 3-3-1.34-3-3-3z';
const _visibilityOffIcon =
    'M12 7c2.76 0 5 2.24 5 5 0 .65-.13 1.26-.36 1.83l2.92 2.92c1.51-1.26 2.7-2.89 3.43-4.75-1.73-4.39-6-7.5-11-7.5-1.4 0-2.74.25-3.98.7l2.16 2.16C10.74 7.13 11.35 7 12 7zM2 4.27l2.28 2.28.46.46C3.08 8.3 1.78 10.02 1 12c1.73 4.39 6 7.5 11 7.5 1.55 0 3.03-.3 4.38-.84l.42.42L19.73 22 21 20.73 3.27 3 2 4.27zM7.53 9.8l1.55 1.55c-.05.21-.08.43-.08.65 0 1.66 1.34 3 3 3 .22 0 .44-.03.65-.08l1.55 1.55c-.67.33-1.41.53-2.2.53-2.76 0-5-2.24-5-5 0-.79.2-1.53.53-2.2zm4.31-.78l3.15 3.15.02-.16c0-1.66-1.34-3-3-3l-.17.01z';

String _svg(String path) =>
    '<svg viewBox="0 0 24 24" width="24" height="24" aria-hidden="true"><path d="$path"/></svg>';

const _css = '''
.sk-credentials { position: relative; display: flex; flex-direction: column; gap: 16px; margin: 0; width: 100%; height: 100%;
  font-family: Roboto, "Segoe UI", system-ui, -apple-system, sans-serif; }
.sk-field { position: relative; display: block; height: 56px; -webkit-tap-highlight-color: transparent; }
.sk-field input { box-sizing: border-box; width: 100%; height: 56px; margin: 0;
  padding: 0 16px 0 48px; border: 1px solid #E8E3FF; border-radius: 10px; background: #FFFFFF;
  color: #111827; font: inherit; font-size: 16px; letter-spacing: 0.15px; outline: none; }
.sk-field input[type="password"], .sk-field input.sk-password { padding-right: 48px; }
.sk-field input:focus { border: 2px solid #6D5EF7; padding-left: 47px; }
.sk-field input.sk-password:focus { padding-right: 47px; }
.sk-field input:-webkit-autofill { -webkit-box-shadow: 0 0 0 40px #FFFFFF inset; }
.sk-field .sk-label { position: absolute; left: 48px; top: 50%; transform: translateY(-50%);
  color: #374151; font-size: 14px; font-weight: 500; letter-spacing: 0.1px; pointer-events: none;
  background: #FFFFFF; padding: 0 4px; margin-left: -4px; transition: all 120ms ease-out; }
.sk-field input:focus + .sk-label, .sk-field input:not(:placeholder-shown) + .sk-label,
.sk-field input:-webkit-autofill + .sk-label { top: 0; left: 16px; font-size: 12px; }
.sk-field input:focus + .sk-label { color: #6D5EF7; }
.sk-field .sk-icon { position: absolute; left: 12px; top: 16px; fill: #4B5563; pointer-events: none; }
.sk-field input:focus ~ .sk-icon { fill: #6D5EF7; }
.sk-field .sk-eye { position: absolute; right: 4px; top: 4px; width: 48px; height: 48px; padding: 12px;
  border: none; border-radius: 50%; background: transparent; fill: #4B5563; cursor: pointer;
  -webkit-tap-highlight-color: transparent; }
.sk-hidden { position: absolute; top: 0; left: 0; width: 1px; height: 1px; margin: 0; padding: 0;
  border: 0; overflow: hidden; clip-path: inset(50%); opacity: 0; pointer-events: none; }
.sk-hint { margin: 4px 16px 0; color: #374151; font-size: 12px; line-height: 16px; }
@media (hover: hover) { .sk-field .sk-eye:hover { background: rgba(17, 24, 39, 0.06); } }
''';

String _escape(String text) => text
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;');

String _fieldHtml({
  required String id,
  required String label,
  required String icon,
  required String attributes,
  bool password = false,
  String? hint,
}) {
  final input = password
      ? '<input name="$id" type="password" class="sk-password" '
            'maxlength="$maxPasswordBytes" placeholder=" " $attributes>'
      : '<input name="$id" type="text" placeholder=" " $attributes>';
  final eye = password
      ? '<button type="button" class="sk-eye" tabindex="-1" '
            'aria-label="Show password">${_svg(_visibilityIcon)}</button>'
      : '';
  final hintHtml = hint == null
      ? ''
      : '<div class="sk-hint">${_escape(hint)}</div>';
  final labelHtml = '<span class="sk-label">${_escape(label)}</span>';
  final iconHtml = '<span class="sk-icon">${_svg(icon)}</span>';
  return '<div><label class="sk-field">$input$labelHtml$iconHtml$eye</label>'
      '$hintHtml</div>';
}

int _nextViewId = 0;

String _name(CredentialFieldType type) => switch (type) {
  CredentialFieldType.username ||
  CredentialFieldType.hiddenUsername => 'username',
  CredentialFieldType.currentPassword => 'current-password',
  CredentialFieldType.newPassword => 'new-password',
  CredentialFieldType.confirmPassword => 'confirm-password',
};

const _usernameAttributes =
    'autocomplete="username" autocapitalize="none" autocorrect="off" '
    'spellcheck="false"';
const _newPasswordAttributes =
    'autocomplete="new-password" minlength="$minPasswordBytes" '
    'passwordrules="minlength: $minPasswordBytes; maxlength: $maxPasswordBytes;"';

String _credentialHtml(CredentialField field, {required bool last}) {
  final name = _name(field.type);
  final enterKey = 'enterkeyhint="${last ? 'go' : 'next'}"';
  return switch (field.type) {
    CredentialFieldType.hiddenUsername =>
      '<input name="$name" type="text" class="sk-hidden" tabindex="-1" '
          'aria-hidden="true" $_usernameAttributes '
          'value="${_escape(field.value ?? '')}">',
    CredentialFieldType.username => _fieldHtml(
      id: name,
      label: 'Username',
      icon: _personIcon,
      attributes: '$_usernameAttributes maxlength="30" $enterKey',
    ),
    CredentialFieldType.currentPassword => _fieldHtml(
      id: name,
      label: field.label ?? 'Password',
      icon: _lockIcon,
      password: true,
      attributes: 'autocomplete="current-password" $enterKey',
    ),
    CredentialFieldType.newPassword => _fieldHtml(
      id: name,
      label: field.label ?? 'Password',
      icon: _lockIcon,
      password: true,
      hint: field.hint,
      attributes: '$_newPasswordAttributes $enterKey',
    ),
    CredentialFieldType.confirmPassword => _fieldHtml(
      id: name,
      label: field.label ?? 'Confirm Password',
      icon: _lockIcon,
      password: true,
      attributes: '$_newPasswordAttributes $enterKey',
    ),
  };
}

class _HtmlCredentialFieldsState extends State<HtmlCredentialFields> {
  final _viewType = 'sk-credential-fields-${_nextViewId++}';
  final _subscriptions = <StreamSubscription<web.Event>>[];
  final _inputs = <web.HTMLInputElement, TextEditingController>{};
  final _focusNode = FocusNode(debugLabel: 'HtmlCredentialFields');

  List<CredentialField> get _visibleFields =>
      widget.fields.where((field) => field.isVisible).toList();

  @override
  void initState() {
    super.initState();
    _injectStyle();
    final form = _buildForm();
    // A tear-off of an interop member doesn't compile for the web.
    // ignore: unnecessary_lambdas
    widget.controller?.submitter = () => form.requestSubmit();
    ui_web.platformViewRegistry.registerViewFactory(_viewType, (_) => form);
  }

  void _injectStyle() {
    if (web.document.getElementById(_styleId) != null) return;
    final style = web.document.createElement('style') as web.HTMLStyleElement
      ..id = _styleId
      ..textContent = _css;
    web.document.head?.append(style);
  }

  web.HTMLFormElement _buildForm() {
    final form = web.document.createElement('form') as web.HTMLFormElement
      ..className = 'sk-credentials'
      ..method = 'post'
      ..action = '#'
      ..noValidate = true;
    final last = _visibleFields.lastOrNull;
    form.innerHTML = widget.fields
        .map((field) => _credentialHtml(field, last: field == last))
        .join()
        .toJS;

    final elements = form.querySelectorAll('input:not(.sk-hidden)');
    for (final (index, field) in _visibleFields.indexed) {
      final element = elements.item(index)! as web.HTMLInputElement;
      final controller = field.controller!;
      _inputs[element] = controller;
      element.value = controller.text;
    }

    void sync() {
      for (final MapEntry(key: element, value: controller) in _inputs.entries) {
        controller.text = element.value;
      }
    }

    final ordered = _inputs.keys.toList();
    for (final (index, element) in ordered.indexed) {
      final next = index + 1 < ordered.length ? ordered[index + 1] : null;
      _subscriptions.addAll([
        element.onKeyDown.listen((event) {
          if (event.key != 'Enter') return;
          event.preventDefault();
          next == null ? form.requestSubmit() : next.focus();
        }),
        element.onFocus.listen((_) {
          if (!_focusNode.hasFocus) _focusNode.requestFocus();
        }),
      ]);
      final eye = element.parentElement?.querySelector('.sk-eye');
      if (eye != null) {
        _subscriptions.add(
          eye.onClick.listen((_) => _toggleVisibility(element, eye)),
        );
      }
    }

    _subscriptions.addAll([
      form.onInput.listen((_) => sync()),
      form.onChange.listen((_) => sync()),
      form.onSubmit.listen((event) {
        event.preventDefault();
        sync();
        widget.onSubmit();
      }),
    ]);
    return form;
  }

  web.HTMLInputElement? get _activeInput {
    final active = web.document.activeElement;
    return _inputs.keys.where((input) => input == active).firstOrNull;
  }

  // Flutter sees Tab before the browser does and moves its own focus, so Tab
  // between the inputs is handled here and left to Flutter only at the ends.
  KeyEventResult _onKeyEvent(FocusNode node, KeyEvent event) {
    if (event is KeyUpEvent || event.logicalKey != LogicalKeyboardKey.tab) {
      return KeyEventResult.ignored;
    }
    final inputs = _inputs.keys.toList();
    final active = _activeInput;
    if (active == null) return KeyEventResult.ignored;
    final target =
        inputs.indexOf(active) +
        (HardwareKeyboard.instance.isShiftPressed ? -1 : 1);
    if (target < 0 || target >= inputs.length) return KeyEventResult.ignored;
    inputs[target].focus();
    return KeyEventResult.handled;
  }

  void _onFocusChange(bool focused) {
    if (!focused) {
      _activeInput?.blur();
    } else if (_activeInput == null) {
      final inputs = _inputs.keys;
      (HardwareKeyboard.instance.isShiftPressed ? inputs.last : inputs.first)
          .focus();
    }
  }

  void _toggleVisibility(web.HTMLInputElement input, web.Element eye) {
    final hidden = input.type == 'password';
    input.type = hidden ? 'text' : 'password';
    eye
      ..innerHTML = _svg(hidden ? _visibilityOffIcon : _visibilityIcon).toJS
      ..ariaLabel = hidden ? 'Hide password' : 'Show password';
  }

  @override
  void dispose() {
    widget.controller?.submitter = null;
    for (final subscription in _subscriptions) {
      subscription.cancel();
    }
    _focusNode.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final visible = _visibleFields;
    final hints = visible.where((field) => field.hint != null).length;
    final height =
        visible.length * _fieldHeight +
        (visible.length - 1) * _fieldGap +
        hints * _hintHeight;
    return SizedBox(
      height: height,
      child: Focus(
        focusNode: _focusNode,
        descendantsAreFocusable: false,
        onKeyEvent: _onKeyEvent,
        onFocusChange: _onFocusChange,
        child: HtmlElementView(viewType: _viewType),
      ),
    );
  }
}
