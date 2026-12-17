import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import './plan.summary.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'api.dart' as api;
import 'api.scope.dart';

class Purchase extends StatelessWidget {
  final PlanSummary current;
  final api.Plan desired;
  final Future<void> Function(Future<api.BillingLookupResponse>) onChange;
  // opens the checkout page the session points at.
  final Future<bool> Function(Uri url) launch;
  final Duration interval;

  const Purchase({
    super.key,
    required this.current,
    required this.desired,
    required this.onChange,
    this.launch = launchUrl,
    this.interval = const Duration(seconds: 5),
  });

  Future<void> _session(
    BuildContext context,
    String plan, {
    List<httpx.Option> options = const [],
  }) async {
    return context.apibilling.session(plan, options: options).then((v) {
      return launch(Uri.parse(v.redirect)).then((ok) {
        if (!ok) throw new Exception("failed to open url");
      });
    });
  }

  Future<api.BillingLookupResponse> poll(BuildContext context) {
    return httpx.withRetry(() => context.apibilling.lookup(options: [context.session.request])).then((v) {
      if (!context.mounted) return v;
      if (v.billing.planId == desired.stripeId) return v;
      return Future.delayed(interval).then((_) => poll(context));
    });
  }

  @override
  Widget build(BuildContext context) {
    return ds.LoadingButton(
      Text("upgrade"),
      disabled: current.id == desired.id,
      onPressed: () async {
        return onChange(
          httpx
              .withRetry(
                () => _session(
                  context,
                  desired.token,
                  options: [context.session.request],
                ),
              )
              .then((_) => poll(context)),
        );
      },
    );
  }
}
