import 'package:material_ui/material_ui.dart';
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class APIBilling {
  final apid.FnBillingLookup lookup;
  final apid.FnBillingCreate create;
  final apid.FnBillingSession session;
  final apid.FnBillingPlans plans;
  final apid.FnBillingAttribution attribution;
  final apid.FnBillingConsumeAttribution consumeAttribution;
  final apid.FnBillingDelete delete;
  final apid.FnBillingSubscribe subscribe;

  const APIBilling({
    this.lookup = apid.lookup,
    this.create = apid.create,
    this.session = apid.session,
    this.plans = apid.plans,
    this.attribution = apid.attribution,
    this.consumeAttribution = apid.consumeAttribution,
    this.delete = apid.delete,
    this.subscribe = apid.subscribe,
  });

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIBilling.fake({
    this.lookup = apifake.lookup,
    this.create = apifake.create,
    this.session = apifake.session,
    this.plans = apifake.plans,
    this.attribution = apifake.attribution,
    this.consumeAttribution = apifake.consumeAttribution,
    this.delete = apifake.delete,
    this.subscribe = apifake.subscribe,
  });
}

class ScopeBilling extends InheritedWidget {
  static const ScopeBilling real = ScopeBilling(api: APIBilling(), child: SizedBox());
  final APIBilling api;

  const ScopeBilling({required this.api, required super.child, super.key});

  // faked unless overridden:
  //   ScopeBilling.fake(Registered(), billing: APIBilling.fake(lookup: _mock))
  factory ScopeBilling.fake(
    Widget child, {
    Key? key,
    APIBilling billing = const APIBilling.fake(),
  }) {
    return ScopeBilling(key: key, api: billing, child: child);
  }

  @override
  bool updateShouldNotify(ScopeBilling old) => false;
}

extension APIBillingContext on BuildContext {
  // the nearest ScopeBilling, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  APIBilling get apibilling => getInheritedWidgetOfExactType<ScopeBilling>()?.api ?? ScopeBilling.real.api;
}
