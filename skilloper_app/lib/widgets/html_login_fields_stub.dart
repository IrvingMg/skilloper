import 'package:material_ui/material_ui.dart';

/// Used outside the browser, such as in VM tests, where there is no DOM.
class HtmlLoginFields extends StatelessWidget {
  final TextEditingController usernameController;
  final TextEditingController passwordController;
  final TextEditingController? confirmPasswordController;
  final String? passwordHint;
  final VoidCallback onSubmit;

  const HtmlLoginFields({
    required this.usernameController,
    required this.passwordController,
    required this.onSubmit,
    this.confirmPasswordController,
    this.passwordHint,
    super.key,
  });

  @override
  Widget build(BuildContext context) => const SizedBox.shrink();
}
