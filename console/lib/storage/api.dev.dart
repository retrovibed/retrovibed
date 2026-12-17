import 'package:retrovibed/discovery/api.dart' as discovery;
import 'package:retrovibed/dht/api.dart' as dht;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/quotas/api.dart' as quotas;
import 'package:retrovibed/torrents/api.dart' as torrents;
import 'api.dart' as storage;

class quotasfake {
  static Future<quotas.QuotaSearchResponse> search({List<httpx.Option> options = const []}) {
    return Future.syncValue(quotas.QuotaSearchResponse());
  }

  static Future<quotas.QuotaFindResponse> get(String id, {List<httpx.Option> options = const []}) {
    return Future.syncValue(quotas.QuotaFindResponse());
  }
}

class storagefake {
  static Future<storage.StorageSettingsResponse> get({List<httpx.Option> options = const []}) {
    return Future.syncValue(storage.StorageSettingsResponse());
  }

  static Future<storage.StorageSettingsResponse> create(
    storage.StorageSettingsResponse req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(req);
  }

  static Future<storage.StorageSettingsResponse> delete({List<httpx.Option> options = const []}) {
    return Future.syncValue(storage.StorageSettingsResponse());
  }
}

class torrentsfake {
  static Future<torrents.TorrentSettings> get({List<httpx.Option> options = const []}) {
    return Future.syncValue(torrents.TorrentSettings());
  }

  static Future<torrents.TorrentSettings> create(
    torrents.TorrentSettings req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(req);
  }

  static Future<torrents.TorrentSettings> delete({List<httpx.Option> options = const []}) {
    return Future.syncValue(torrents.TorrentSettings());
  }
}

class dhtfake {
  static Future<dht.DHTSettings> get({List<httpx.Option> options = const []}) {
    return Future.syncValue(dht.DHTSettings());
  }

  static Future<dht.DHTSettings> create(dht.DHTSettings req, {List<httpx.Option> options = const []}) {
    return Future.syncValue(req);
  }
}

class discoverysettingsfake {
  static Future<discovery.DiscoverySettings> get({List<httpx.Option> options = const []}) {
    return Future.syncValue(discovery.DiscoverySettings());
  }

  static Future<discovery.DiscoverySettings> create(
    discovery.DiscoverySettings req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(req);
  }
}
