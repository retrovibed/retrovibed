import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;

// EmptyResults is shown in place of the discovery grid when a network
// search turns up nothing, offering a CTA to queue a peer-to-peer search.
class EmptyResults extends StatelessWidget {
  static const kPadding = const EdgeInsets.all(ds.Defaults.kPaddingDouble);
  final EdgeInsets padding;
  final Widget activation;
  final Alignment alignment;

  const EmptyResults(this.activation, {super.key, this.padding = kPadding, this.alignment = Alignment.center});

  @override
  Widget build(BuildContext context) {
    return ds.EmptyResults(
      padding: padding,
      alignment: alignment,
      [
        Text(
          "no candidates found on the network for this search",
          textAlign: TextAlign.center,
          style: TextStyle(
            color: Theme.of(context).colorScheme.onSurface.withValues(alpha: 0.6),
          ),
        ),
        activation,
      ],
    );
  }
}
