import 'dart:core' hide Duration;
import 'dart:core' as core show Duration;

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/empty.dart' show Empty;
import 'package:retrovibed/design.kit/errors.dart' as errors;
import 'package:retrovibed/design.kit/flutterx.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' hide Instant, Span;
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template show Instant, Span;
import 'package:retrovibed/design.kit/noop.dart' as noop;
import 'package:retrovibed/design.kit/stateful.dart';
import 'package:retrovibed/timex.dart' as timex;

// a timestamp written in a golang time layout, see timex.Layout. readonly shows the parts as text,
// otherwise pressing or focusing it swaps the parts for boxes to edit them, onChanged receives UTC.
class Instant extends StatelessWidget {
  final DateTime value;
  final String layout;
  final bool readonly;
  final ValueChanged<DateTime> onChanged;
  // called with the current value when the display is pressed or gains focus.
  final ValueChanged<DateTime> onFocus;
  // shown in place of the parts for timex.inf and timex.neginf.
  final Widget inf;
  final Widget ninf;

  const Instant(
    this.value, {
    super.key,
    this.layout = timex.Layout.datetime,
    this.readonly = false,
    this.onChanged = noop.fnNoop,
    this.onFocus = noop.fnNoop,
    this.inf = Empty,
    this.ninf = Empty,
  });

  @override
  Widget build(BuildContext context) {
    final t = template.Instant(timex.Layout(layout));
    final placeholder = value.isAtSameMomentAs(timex.inf)
        ? inf
        : value.isAtSameMomentAs(timex.neginf)
        ? ninf
        : null;
    return readonly
        ? ReadOnly<DateTime>(value, template: t, placeholder: placeholder)
        : Editable<DateTime>(value, template: t, placeholder: placeholder, onChanged: onChanged, onFocus: onFocus);
  }
}

// a duration written in a layout of days 02, hours 15, minutes 04, seconds 05, fractions .000 and the sign ±,
// see timex.Layout. the largest part is the total, so 15:04:05 holds 100 hours as 100:00:00. readonly shows
// the parts as text, otherwise pressing or focusing it swaps the parts for boxes to edit them.
class Duration extends StatelessWidget {
  final core.Duration value;
  final String layout;
  final bool readonly;
  final ValueChanged<core.Duration> onChanged;
  // called with the current value when the display is pressed or gains focus.
  final ValueChanged<core.Duration> onFocus;

  const Duration(
    this.value, {
    super.key,
    this.layout = '15:04:05',
    this.readonly = false,
    this.onChanged = noop.fnNoop,
    this.onFocus = noop.fnNoop,
  });

  @override
  Widget build(BuildContext context) {
    final t = template.Span(timex.Layout(layout));
    return readonly
        ? ReadOnly<core.Duration>(value, template: t)
        : Editable<core.Duration>(value, template: t, onChanged: onChanged, onFocus: onFocus);
  }
}

// every digit the same width in the same font, used by the display and the editable boxes.
const _tabular = TextStyle(fontFeatures: [FontFeature.tabularFigures()]);

// the width of n digits, they are tabular so any digits measure the same.
double _digits(BuildContext context, TextStyle style, int n) {
  final painter = TextPainter(
    text: TextSpan(text: '0' * n, style: style),
    textScaler: MediaQuery.textScalerOf(context),
    textDirection: TextDirection.ltr,
  )..layout();
  return painter.width;
}

// the value written in the template, one widget per piece.
class ReadOnly<V> extends StatelessWidget {
  final V value;
  final Template<V> template;
  // called with the index of the piece pressed, the text between inputs counts as the next input.
  final ValueChanged<int?> onPress;
  // shown in place of the parts, null shows them.
  final Widget? placeholder;

  const ReadOnly(this.value, {super.key, required this.template, this.onPress = noop.fnNoop, this.placeholder});

  @override
  Widget build(BuildContext context) {
    if (placeholder != null) return placeholder!;

    final shown = template.edit(value);
    final pieces = template.pieces;
    final parts = <Widget>[];
    int? input;

    for (var i = pieces.length - 1; i >= 0; i--) {
      final part = pieces[i].part;
      if (part != null && part.numeric) input = i;

      if (template.hidden(i, shown)) continue;

      final target = input;
      final text = Text(part?.format(shown) ?? pieces[i].literal);
      parts.add(
        Listener(
          // not a gesture, so it is seen even though a button around it wins the tap.
          onPointerDown: (_) => onPress(target),
          // digits take the width of their editable boxes, so entering edit mode does not shift anything.
          child: part != null && part.numeric
              ? SizedBox(
                  width: _digits(
                    context,
                    DefaultTextStyle.of(context).style.merge(_tabular),
                    part.boxes * part.width(shown),
                  ),
                  child: Center(child: text),
                )
              : text,
        ),
      );
    }

    return Tooltip(
      message: template.describe(value),
      // the same digit widths as the editable boxes, so entering edit mode does not shift anything.
      child: DefaultTextStyle.merge(
        style: _tabular,
        child: FittedBox(
          fit: BoxFit.scaleDown,
          child: Row(mainAxisSize: MainAxisSize.min, children: parts.reversed.toList()),
        ),
      ),
    );
  }
}

// the parts in a button, pressing it swaps the button in place for boxes to edit it,
// Return accepts and Escape cancels, onChanged receives the committed value. fills the width of the parent,
// like flex: 1.
class Editable<V> extends StatefulWidget {
  final V value;
  final Template<V> template;
  final ValueChanged<V> onChanged;
  // called with the current value when the display is pressed or gains focus.
  final ValueChanged<V> onFocus;
  // shown in place of the parts, null shows them.
  final Widget? placeholder;

  const Editable(
    this.value, {
    super.key,
    required this.template,
    required this.onChanged,
    required this.onFocus,
    this.placeholder,
  });

  @override
  State<Editable<V>> createState() => _EditableState<V>();
}

class _EditableState<V> extends State<Editable<V>> {
  bool _editing = false;
  // the piece pressed in display mode, the editor focuses its box, null focuses the first.
  int? _pressed;

  void _edit(bool v) => setState(() => _editing = v);

  // gaining focus enters edit mode, so a click is the same as focus.
  void _focus(bool focused) {
    if (focused) widget.onFocus(widget.value);
    _edit(focused);
  }

  void _close() {
    _pressed = null;
    _edit(false);
  }

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: double.infinity,
      child: OutlinedButton(
        onPressed: _editing ? () {} : () => _focus(true),
        // the boxes take focus from the button when editing starts.
        onFocusChange: (focused) {
          if (!_editing) _focus(focused);
        },
        child: _editing
            ? _Editor<V>(
                widget.value,
                template: widget.template,
                onChanged: widget.onChanged,
                start: _pressed,
                onClose: _close,
              )
            : ReadOnly<V>(
                widget.value,
                template: widget.template,
                placeholder: widget.placeholder,
                onPress: (i) => _pressed = i,
              ),
      ),
    );
  }
}

// the edit mode, built when it replaces the button so the boxes always start from the current value.
class _Editor<V> extends StatefulWidget {
  final V value;
  final Template<V> template;
  final ValueChanged<V> onChanged;
  // the piece whose box takes focus, null for the first.
  final int? start;
  final VoidCallback onClose;

  const _Editor(
    this.value, {
    required this.template,
    required this.onChanged,
    this.start,
    required this.onClose,
  });

  @override
  State<_Editor<V>> createState() => _EditorState<V>();
}

class _EditorState<V> extends State<_Editor<V>> with Stateful<_Editor<V>>, LoadingState<_Editor<V>> {
  // the value once a part has been set, a part that can't hold what was typed leaves it as it was.
  V? _edited;
  V get _draft => _edited ?? widget.template.edit(widget.value);
  // covers the boxes, so focus lost from all of them can be seen.
  final FocusNode _focus = FocusNode(canRequestFocus: false, skipTraversal: true);
  // the box that starts focused.
  final FocusNode _target = FocusNode();

  @override
  void initState() {
    super.initState();
    assert(widget.template.editable, 'layout ${widget.template.source} has a token that cannot be edited');

    // autofocus does not take when the button that was clicked is replaced, so focus it directly.
    postframe(() {
      if (mounted) _target.requestFocus();
    });
  }

  @override
  void dispose() {
    _target.dispose();
    _focus.dispose();
    super.dispose();
  }

  // takes the draft a part set, a part that can't hold the value is shown as the error.
  void _apply(Future<V> next) {
    next.then(
      (d) {
        setState(() {
          _edited = d;
          cause = errors.Cause.zero;
        });
      },
      onError: (Object e) {
        setState(
          () => cause = errors.errors.cause.text(
            e is FormatException ? e.message : '$e',
            onTap: () => this.cause = errors.Cause.zero,
          ),
        );
      },
    );
  }

  void _commit() {
    widget.onChanged(widget.template.commit(_draft));
    widget.onClose();
  }

  @override
  Widget build(BuildContext context) {
    final pieces = widget.template.pieces;
    final inputs = [
      for (var i = 0; i < pieces.length; i++)
        if (pieces[i].part?.numeric ?? false) i,
    ];
    final start = inputs.contains(widget.start) ? widget.start : inputs.firstOrNull;
    final children = <Widget>[];

    for (var i = 0; i < pieces.length; i++) {
      final part = pieces[i].part;
      if (part == null) {
        children.add(Text(pieces[i].literal));
      } else if (part.toggle) {
        children.add(
          TextButton(
            // no padding or minimum size, so it sits on the same baseline as the text and boxes around it.
            style: TextButton.styleFrom(
              padding: EdgeInsets.zero,
              minimumSize: Size.zero,
              tapTargetSize: MaterialTapTargetSize.shrinkWrap,
            ),
            onPressed: () => _apply(part.flip(_draft)),
            child: Text(part.format(_draft)),
          ),
        );
      } else if (!part.numeric) {
        children.add(Text(part.format(_draft)));
      } else {
        for (var c = 0; c < part.boxes; c++) {
          children.add(
            _Part(
              // a box reads its text once, so a layout that moves a part gets a new box.
              key: ValueKey((part, c)),
              part.value(_draft, chunk: c),
              part.width(_draft),
              limit: part.limit(_draft),
              pad: part.pad,
              onChanged: (v) => _apply(part.set(_draft, v, chunk: c)),
              focusNode: i == start && c == 0 ? _target : null,
              onSubmitted: _commit,
            ),
          );
        }
      }
    }

    return CallbackShortcuts(
      bindings: {const SingleActivator(LogicalKeyboardKey.escape): widget.onClose},
      child: Focus(
        focusNode: _focus,
        onFocusChange: (focused) {
          if (!focused) widget.onClose();
        },
        // a click on a non focusable area does not move focus, so it is also treated as leaving.
        child: TapRegion(
          onTapOutside: (_) => widget.onClose(),
          child: FocusTraversalGroup(
            child: errors.Boundary(
              cause: cause,
              // the same as the display, the tabular setting can change the separators too.
              DefaultTextStyle.merge(
                style: _tabular,
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  child: Row(mainAxisSize: MainAxisSize.min, children: children),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

// a digits only box for one part.
class _Part extends StatelessWidget {
  final int value;
  // the digits the box is wide for.
  final int max;
  // the most digits the box accepts.
  final int limit;
  // the digits shown at least, the rest of the box is empty.
  final int pad;
  final ValueChanged<int> onChanged;
  final FocusNode? focusNode;
  final VoidCallback onSubmitted;

  const _Part(
    this.value,
    this.max, {
    super.key,
    required this.limit,
    required this.pad,
    required this.onChanged,
    this.focusNode,
    required this.onSubmitted,
  });

  @override
  Widget build(BuildContext context) {
    // the display text style, inherited from the button, so only the border changes between modes.
    final style = DefaultTextStyle.of(context).style.merge(_tabular);

    // the digits are tabular, so the box is exactly as wide as its digits. the field needs a pixel for
    // the cursor, which overflows into the neighbors so the text stays where the display puts it.
    final width = _digits(context, style, max);
    final field = width + 2;

    return Align(
      widthFactor: width / field,
      heightFactor: 1,
      child: SizedBox(
        width: field,
        child: TextFormField(
          initialValue: value.toString().padLeft(pad, '0'),
          cursorWidth: 1,
          maxLines: 1,
          maxLength: limit,
          textAlign: TextAlign.center,
          style: style,
          focusNode: focusNode,
          keyboardType: TextInputType.number,
          inputFormatters: [FilteringTextInputFormatter.digitsOnly],
          decoration: const InputDecoration(
            isDense: true,
            counterText: '',
            contentPadding: EdgeInsets.zero,
            border: InputBorder.none,
            enabledBorder: InputBorder.none,
            focusedBorder: InputBorder.none,
          ),
          onChanged: (s) => onChanged(int.tryParse(s) ?? 0),
          onFieldSubmitted: (_) => onSubmitted(),
        ),
      ),
    );
  }
}
