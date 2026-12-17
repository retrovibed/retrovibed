import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/discovery/api.dart' as discovery;
import 'package:retrovibed/dht/api.dart' as dht;
import 'package:retrovibed/quotas/api.dart' as quotas;
import 'package:retrovibed/torrents/api.dart' as torrents;
import 'api.dart' as storage;
import 'api.dev.dart' as apifake;

class APIQuotas {
  final quotas.FnQuotasSearch search;
  final quotas.FnQuotasGet get;

  const APIQuotas({this.search = quotas.api.search, this.get = quotas.api.get});

  const APIQuotas.fake({this.search = apifake.quotasfake.search, this.get = apifake.quotasfake.get});
}

class APIStorage {
  final storage.FnStorageGet get;
  final storage.FnStorageCreate create;
  final storage.FnStorageDelete delete;

  const APIStorage({this.get = storage.api.get, this.create = storage.api.create, this.delete = storage.api.delete});

  const APIStorage.fake({
    this.get = apifake.storagefake.get,
    this.create = apifake.storagefake.create,
    this.delete = apifake.storagefake.delete,
  });
}

class APITorrents {
  final torrents.FnTorrentsGet get;
  final torrents.FnTorrentsCreate create;
  final torrents.FnTorrentsDelete delete;

  const APITorrents({
    this.get = torrents.api.get,
    this.create = torrents.api.create,
    this.delete = torrents.api.delete,
  });

  const APITorrents.fake({
    this.get = apifake.torrentsfake.get,
    this.create = apifake.torrentsfake.create,
    this.delete = apifake.torrentsfake.delete,
  });
}

class APIDHT {
  final dht.FnDHTGet get;
  final dht.FnDHTCreate create;

  const APIDHT({this.get = dht.api.get, this.create = dht.api.create});

  const APIDHT.fake({this.get = apifake.dhtfake.get, this.create = apifake.dhtfake.create});
}

class APIDiscoverySettings {
  final discovery.FnDiscoverySettingsGet get;
  final discovery.FnDiscoverySettingsCreate create;

  const APIDiscoverySettings({this.get = discovery.configuration.get, this.create = discovery.configuration.create});

  const APIDiscoverySettings.fake({
    this.get = apifake.discoverysettingsfake.get,
    this.create = apifake.discoverysettingsfake.create,
  });
}

class EndpointsSettings {
  final APIQuotas quotas;
  final APIStorage storage;
  final APITorrents torrents;
  final APIDHT dht;
  final APIDiscoverySettings discovery;

  const EndpointsSettings({
    this.quotas = const APIQuotas(),
    this.storage = const APIStorage(),
    this.torrents = const APITorrents(),
    this.dht = const APIDHT(),
    this.discovery = const APIDiscoverySettings(),
  });
}

class ScopeSettings extends InheritedWidget {
  static const ScopeSettings real = ScopeSettings(api: EndpointsSettings(), child: SizedBox());
  final EndpointsSettings api;

  const ScopeSettings({required this.api, required super.child, super.key});

  // faked unless overridden:
  //   ScopeSettings.fake(NetworkSettings(), torrents: APITorrents.fake(get: _mock))
  factory ScopeSettings.fake(
    Widget child, {
    Key? key,
    APIQuotas quotas = const APIQuotas.fake(),
    APIStorage storage = const APIStorage.fake(),
    APITorrents torrents = const APITorrents.fake(),
    APIDHT dht = const APIDHT.fake(),
    APIDiscoverySettings discovery = const APIDiscoverySettings.fake(),
  }) {
    return ScopeSettings(
      key: key,
      api: EndpointsSettings(quotas: quotas, storage: storage, torrents: torrents, dht: dht, discovery: discovery),
      child: child,
    );
  }

  @override
  bool updateShouldNotify(ScopeSettings old) => false;
}

extension APISettingsContext on BuildContext {
  // the nearest ScopeSettings, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  EndpointsSettings get apisettings => getInheritedWidgetOfExactType<ScopeSettings>()?.api ?? ScopeSettings.real.api;
}
