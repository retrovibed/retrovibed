import 'package:material_ui/material_ui.dart';
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class APIDaemons {
  final apid.FnDaemonsSearch search;
  final apid.FnDaemonsCreate create;
  final apid.FnDaemonsUpdate update;
  final apid.FnDaemonsUpdate download;
  final apid.FnDaemonsTouch touch;
  final apid.FnDaemonsReachable reachable;
  final apid.FnDaemonsConnectable connectable;
  final apid.FnDaemonsDelete delete;
  final apid.FnDaemonsDiscover discover;
  final apid.FnDaemonsLatest latest;

  const APIDaemons({
    this.search = apid.daemons.search,
    this.create = apid.daemons.create,
    this.update = apid.daemons.update,
    this.download = apid.daemons.download,
    this.touch = apid.daemons.touch,
    this.reachable = apid.daemons.reachable,
    this.connectable = apid.daemons.connectable,
    this.delete = apid.daemons.delete,
    this.discover = apid.daemons.discover,
    this.latest = apid.daemons.latest,
  });

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIDaemons.fake({
    this.search = apifake.daemons.search,
    this.create = apifake.daemons.create,
    this.update = apifake.daemons.update,
    this.download = apifake.daemons.update,
    this.touch = apifake.daemons.touch,
    this.reachable = apifake.daemons.reachable,
    this.connectable = apifake.daemons.connectable,
    this.delete = apifake.daemons.delete,
    this.discover = apifake.daemons.discover,
    this.latest = apifake.daemons.latest,
  });
}

class APIProfiles {
  final apid.FnProfilesSearch search;
  final apid.FnProfilesCreate create;
  final apid.FnProfilesFind find;
  final apid.FnProfilesEnable enable;
  final apid.FnProfilesUpdate update;
  final apid.FnProfilesDisable disable;

  const APIProfiles({
    this.search = apid.profiles.search,
    this.create = apid.profiles.create,
    this.find = apid.profiles.find,
    this.enable = apid.profiles.enable,
    this.update = apid.profiles.update,
    this.disable = apid.profiles.disable,
  });

  const APIProfiles.fake({
    this.search = apifake.profiles.search,
    this.create = apifake.profiles.create,
    this.find = apifake.profiles.find,
    this.enable = apifake.profiles.enable,
    this.update = apifake.profiles.update,
    this.disable = apifake.profiles.disable,
  });
}

class APIAuthz {
  final apid.FnAuthzCurrent current;
  final apid.FnAuthzGet get;
  final apid.FnAuthzGrant grant;
  final apid.FnAuthzRevoke revoke;

  const APIAuthz({
    this.current = apid.authz.current,
    this.get = apid.authz.get,
    this.grant = apid.authz.grant,
    this.revoke = apid.authz.revoke,
  });

  const APIAuthz.fake({
    this.current = apifake.authz.current,
    this.get = apifake.authz.get,
    this.grant = apifake.authz.grant,
    this.revoke = apifake.authz.revoke,
  });
}

class EndpointsMeta {
  final APIDaemons daemons;
  final APIProfiles profiles;
  final APIAuthz authz;

  const EndpointsMeta({
    this.daemons = const APIDaemons(),
    this.profiles = const APIProfiles(),
    this.authz = const APIAuthz(),
  });
}

class ScopeMeta extends InheritedWidget {
  static const ScopeMeta real = ScopeMeta(api: EndpointsMeta(), child: SizedBox());
  final EndpointsMeta api;

  const ScopeMeta({required this.api, required super.child, super.key});

  // every group is faked unless overridden:
  //   ScopeMeta.fake(DaemonList(), daemons: APIDaemons.fake(search: apifake.daemons.empty))
  factory ScopeMeta.fake(
    Widget child, {
    Key? key,
    APIDaemons daemons = const APIDaemons.fake(),
    APIProfiles profiles = const APIProfiles.fake(),
    APIAuthz authz = const APIAuthz.fake(),
  }) {
    return ScopeMeta(
      key: key,
      child: child,
      api: EndpointsMeta(daemons: daemons, profiles: profiles, authz: authz),
    );
  }

  @override
  bool updateShouldNotify(ScopeMeta old) => false;
}

extension APIMetaContext on BuildContext {
  // the nearest ScopeMeta, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  EndpointsMeta get apimeta => getInheritedWidgetOfExactType<ScopeMeta>()?.api ?? ScopeMeta.real.api;
}
