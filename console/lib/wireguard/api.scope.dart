import 'package:material_ui/material_ui.dart';
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class APIWireguard {
  final apid.FnWireguardGet get;
  final apid.FnWireguardUpload upload;
  final apid.FnWireguardCurrent current;
  final apid.FnWireguardUpdate update;
  final apid.FnWireguardTouch touch;
  final apid.FnWireguardDelete delete;

  const APIWireguard({
    this.get = apid.wireguard.get,
    this.upload = apid.wireguard.upload,
    this.current = apid.wireguard.current,
    this.update = apid.wireguard.update,
    this.touch = apid.wireguard.touch,
    this.delete = apid.wireguard.delete,
  });

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIWireguard.fake({
    this.get = apifake.wireguard.get,
    this.upload = apifake.wireguard.upload,
    this.current = apifake.wireguard.current,
    this.update = apifake.wireguard.update,
    this.touch = apifake.wireguard.touch,
    this.delete = apifake.wireguard.delete,
  });
}

class ScopeWireguard extends InheritedWidget {
  static const ScopeWireguard real = ScopeWireguard(api: APIWireguard(), child: SizedBox());
  final APIWireguard api;

  const ScopeWireguard({required this.api, required super.child, super.key});

  // faked unless overridden:
  //   ScopeWireguard.fake(ListDisplay(), wireguard: APIWireguard.fake(get: _mock))
  factory ScopeWireguard.fake(
    Widget child, {
    Key? key,
    APIWireguard wireguard = const APIWireguard.fake(),
  }) {
    return ScopeWireguard(key: key, api: wireguard, child: child);
  }

  @override
  bool updateShouldNotify(ScopeWireguard old) => false;
}

extension APIWireguardContext on BuildContext {
  // the nearest ScopeWireguard, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  APIWireguard get apiwireguard => getInheritedWidgetOfExactType<ScopeWireguard>()?.api ?? ScopeWireguard.real.api;
}
