import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

/// Slider paired with a text box, so a whole number in [min]..[max] can be dragged or typed.
class SliderNumberField extends StatefulWidget {
  final int value;
  final int min;
  final int max;
  final ValueChanged<int>? onChanged;

  const SliderNumberField({
    required this.value,
    required this.min,
    required this.max,
    this.onChanged,
    super.key,
  });

  @override
  State<SliderNumberField> createState() => _SliderNumberFieldState();
}

class _SliderNumberFieldState extends State<SliderNumberField> {
  late final TextEditingController _controller;
  final FocusNode _focusNode = FocusNode();

  @override
  void initState() {
    super.initState();
    _controller = TextEditingController(text: '${widget.value}');
    _focusNode.addListener(() {
      if (!_focusNode.hasFocus) _commit();
    });
  }

  @override
  void didUpdateWidget(SliderNumberField oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (!_focusNode.hasFocus && _controller.text != '${widget.value}') {
      _controller.text = '${widget.value}';
    }
  }

  @override
  void dispose() {
    _controller.dispose();
    _focusNode.dispose();
    super.dispose();
  }

  void _commit() {
    final parsed = int.tryParse(_controller.text) ?? widget.value;
    final clamped = parsed.clamp(widget.min, widget.max);
    _controller.text = '$clamped';
    if (clamped != widget.value) widget.onChanged?.call(clamped);
  }

  void _onTyped(String text) {
    final parsed = int.tryParse(text);
    if (parsed != null && parsed >= widget.min && parsed <= widget.max) {
      widget.onChanged?.call(parsed);
    }
  }

  @override
  Widget build(BuildContext context) {
    final onChanged = widget.onChanged;
    return Row(
      children: [
        Expanded(
          child: Slider(
            value: widget.value.toDouble(),
            min: widget.min.toDouble(),
            max: widget.max.toDouble(),
            divisions: widget.max - widget.min,
            label: '${widget.value}',
            onChanged: onChanged == null
                ? null
                : (v) {
                    _focusNode.unfocus();
                    onChanged(v.round());
                  },
          ),
        ),
        SizedBox(
          width: 64,
          child: TextField(
            controller: _controller,
            focusNode: _focusNode,
            enabled: onChanged != null,
            textAlign: TextAlign.center,
            keyboardType: TextInputType.number,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly],
            onChanged: _onTyped,
            onSubmitted: (_) => _commit(),
            decoration: const InputDecoration(
              border: OutlineInputBorder(),
              isDense: true,
            ),
          ),
        ),
      ],
    );
  }
}
