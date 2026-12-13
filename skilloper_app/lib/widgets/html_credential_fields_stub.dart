import 'package:material_ui/material_ui.dart';

import 'credential_field.dart';

/// Used outside the browser, such as in VM tests, where there is no DOM.
class HtmlCredentialFields extends StatelessWidget {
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
  Widget build(BuildContext context) => const SizedBox.shrink();
}
