import 'package:material_ui/material_ui.dart';
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class APIRemote {
  final apid.FnRemoteListen listen;
  final apid.FnRemoteConnect connect;

  const APIRemote({
    this.listen = apid.remotecontrol.listen,
    this.connect = apid.remotecontrol.connect,
  });

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIRemote.fake({
    this.listen = apifake.remotecontrol.listen,
    this.connect = apifake.remotecontrol.connect,
  });
}

class ScopeRemote extends InheritedWidget {
  static const ScopeRemote real = ScopeRemote(api: APIRemote(), child: SizedBox());
  final APIRemote api;

  const ScopeRemote({required this.api, required super.child, super.key});

  // faked unless overridden:
  //   ScopeRemote.fake(RemoteControlListener(child), remote: APIRemote.fake(listen: _mock))
  factory ScopeRemote.fake(
    Widget child, {
    Key? key,
    APIRemote remote = const APIRemote.fake(),
  }) {
    return ScopeRemote(key: key, api: remote, child: child);
  }

  @override
  bool updateShouldNotify(ScopeRemote old) => false;
}

extension APIRemoteContext on BuildContext {
  // the nearest ScopeRemote, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  APIRemote get apiremote => getInheritedWidgetOfExactType<ScopeRemote>()?.api ?? ScopeRemote.real.api;
}
