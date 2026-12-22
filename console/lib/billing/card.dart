import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import './registered.dart';
import './plan.summary.dart';
import './settings.dart';
import './cancellation.dart';

class Card extends StatelessWidget {
  final EdgeInsets? margin;
  final Function(Widget w) onPressed;
  const Card({super.key, required this.onPressed, this.margin});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);
    final billing = Registered.of(context);
    final plan = PlanSummary.fromID(billing.plan.id);
    final tappable = context.developer.subscription && context.session.current.isNotZero;
    final tap = () => onPressed(
      Settings(padding: defaults.padding),
    );

    return ds.Card(
      alignment: Alignment.center,
      margin: this.margin ?? defaults.margin,
      help: ds.Hint(const Text("view your account plan and billing details")),
      onTap: tappable ? tap : null,
      Column(
        spacing: defaults.spacing,
        children: [
          Text("Account", style: theme.textTheme.titleMedium),
          DefaultTextStyle.merge(
            style: TextStyle(
              fontWeight: FontWeight.bold,
              fontSize: 16.0,
            ),
            child: plan.description,
          ),
          DefaultTextStyle.merge(
            style: theme.textTheme.bodySmall,
            child: plan.price,
          ),
          ds.Timestamp.iso8601(
            leading: Text("Ends: "),
            billing.current.subscriptionEndedAt,
          ),
          if (context.session.current.isNotZero) CancellationButton(),
        ],
      ),
    );
  }
}
