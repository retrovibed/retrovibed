import 'package:material_ui/material_ui.dart' as m;
import 'package:retrovibed/design.kit/theme.defaults.dart' as theming;

class Container extends m.StatefulWidget {
  final m.Widget child;
  final m.EdgeInsets padding;
  final m.EdgeInsets margin;
  final m.BoxDecoration decoration;
  final m.BoxConstraints? constraints;
  final m.Alignment? alignment;
  final m.Clip clipBehavior;

  Container(
    this.child, {
    super.key,
    this.alignment,
    this.constraints,
    this.decoration = const m.BoxDecoration(),
    this.padding = m.EdgeInsets.zero,
    this.margin = m.EdgeInsets.zero,
    this.clipBehavior = m.Clip.none,
  });

  @override
  m.State<Container> createState() => _ContainerState();
}

class _ContainerState extends m.State<Container> {
  // the text selection's focus node. a _FocusWithin, so clicking into a focus-within
  // widget below (e.g. Carousel) doesn't pull focus out of it.
  final _focus = _FocusWithin(debugLabel: 'ds.container.selection');

  @override
  void dispose() {
    _focus.dispose();
    super.dispose();
  }

  @override
  m.Widget build(m.BuildContext context) {
    final defaults = theming.Defaults.of(context);
    return m.Container(
      constraints: widget.constraints,
      alignment: widget.alignment,
      clipBehavior: widget.clipBehavior,
      margin: widget.margin,
      padding: widget.padding,
      decoration: widget.decoration.copyWith(
        borderRadius: widget.decoration.borderRadius ?? defaults.borderRadius,
      ),
      child: m.SelectionArea(
        focusNode: _focus,
        child: widget.child,
      ),
    );
  }
}

/// a focus node that ignores its own focus requests while focus is already within it.
/// a SelectionArea requests focus on every mouse click inside it (for ctrl+c); with this
/// node it only does so when nothing inside already holds focus, so widgets below keep
/// theirs. ctrl+c still works either way: the copy action sits above the focused widget.
class _FocusWithin extends m.FocusNode {
  _FocusWithin({super.debugLabel});

  @override
  void requestFocus([m.FocusNode? node]) {
    if (node == null && hasFocus) return;
    super.requestFocus(node);
  }
}
