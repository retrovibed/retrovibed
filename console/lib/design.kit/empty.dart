import 'package:material_ui/material_ui.dart';
import 'theme.defaults.dart';
import 'container.dart' as c;

const Widget? NullWidget = null;
const EmptyWidget Empty = EmptyWidget();

// the placeholder for 'nothing to render'. a dedicated type so helpers can hang off Empty.
class EmptyWidget extends SizedBox {
  const EmptyWidget() : super.shrink();

  // returns Empty when v is Empty, otherwise the provided widget. useful for decorating an
  // optional widget: ds.Empty.maybe(_overlay, Decorated(_overlay)).
  Widget maybe(Widget v, Widget otherwise) => v == this ? this : otherwise;

  // returns w when v is Empty, otherwise Empty. useful for toggling an overlay open and closed:
  // _overlay = ds.Empty.swap(_overlay, Form()).
  Widget swap(Widget v, Widget w) => v == this ? w : this;
}

// EmptyResults is shown in place of the discovery grid when a network
// search turns up nothing, offering a CTA to queue a peer-to-peer search.
class EmptyResults extends StatelessWidget {
  static const kPadding = const EdgeInsets.all(Defaults.kPaddingDouble);
  final EdgeInsets padding;
  final List<Widget> children;
  final Alignment alignment;
  final double spacing;

  const EmptyResults(
    this.children, {
    super.key,
    this.padding = kPadding,
    this.alignment = Alignment.center,
    this.spacing = Defaults.kSpacing,
  });

  @override
  Widget build(BuildContext context) {
    return c.Container(
      padding: padding,
      alignment: alignment,
      Column(
        mainAxisSize: MainAxisSize.min,
        spacing: spacing,
        children: children,
      ),
    );
  }
}
