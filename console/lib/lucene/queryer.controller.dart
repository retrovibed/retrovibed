import 'package:flutter/widgets.dart';
import 'package:material_ui/material_ui.dart' show Theme;
import 'package:retrovibed/designkit.dart' as ds;
import 'field.dart';

// a text controller that shows the hint of a field as ghost text once its name is typed, after:<hint>. what is
// typed replaces the hint from the front, by length and not by value, after:2026<-01-15...>, and the hint is
// gone once what is typed is as long as it. what is typed past the valid part of a value is shown in the error
// color. only the display is changed, the text is exactly what was typed.
class QueryController extends TextEditingController {
  QueryController({super.text});

  // the fields to take the hints from, set by the Queryer.
  List<Field> fields = const [];

  // the last field name written, with its @ when it has one, and what is typed after its colon.
  ({Field field, int start})? get _current {
    ({Field field, int start})? current;
    for (final f in fields) {
      final found = RegExp('(?:^|\\s)@?${RegExp.escape(f.name)}:').allMatches(text).lastOrNull;
      if (found == null || found.end <= (current?.start ?? -1)) continue;
      current = (field: f, start: found.end);
    }
    return current;
  }

  @override
  TextSpan buildTextSpan({required BuildContext context, TextStyle? style, required bool withComposing}) {
    final current = _current;
    if (current == null) return super.buildTextSpan(context: context, style: style, withComposing: withComposing);

    final typed = text.substring(current.start);
    // where what is typed stops being valid.
    final bad =
        current.start +
        switch (current.field.parse(typed)) {
          ds.Ok() => typed.length,
          ds.Failed(error: Invalid(:final valid)) => valid,
          ds.Failed() => 0,
        };

    // the ghost is only at the end of the text, with the caret there.
    String? ghost;
    final hint = current.field.hint;
    if (selection.isCollapsed && selection.baseOffset == text.length && typed.length < hint.length) {
      ghost = hint.substring(typed.length);
    }

    if (ghost == null && bad >= text.length) {
      return super.buildTextSpan(context: context, style: style, withComposing: withComposing);
    }

    return TextSpan(
      style: style,
      children: [
        TextSpan(text: text.substring(0, bad)),
        if (bad < text.length)
          TextSpan(
            text: text.substring(bad),
            style: TextStyle(color: Theme.of(context).colorScheme.error),
          ),
        if (ghost != null)
          TextSpan(
            text: ghost,
            style: TextStyle(color: Theme.of(context).hintColor),
          ),
      ],
    );
  }
}
