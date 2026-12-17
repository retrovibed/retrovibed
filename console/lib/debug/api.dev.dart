import 'package:retrovibed/ddisc/api.dart' as ddisc;
import 'package:retrovibed/dhtx/api.dart' as dhtx;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/netmonx/api.dart' as netmonx;
import 'package:retrovibed/torrentx/api.dart' as torrentx;

class diagnostics {
  static Future<torrentx.TorrentMetricsResponse> torrent({List<httpx.Option> options = const []}) {
    return Future.syncValue(torrentx.TorrentMetricsResponse());
  }

  static Future<dhtx.DHTMetricsResponse> dht({List<httpx.Option> options = const []}) {
    return Future.syncValue(dhtx.DHTMetricsResponse());
  }

  static Future<ddisc.DiscoveryMetricsResponse> discovery({List<httpx.Option> options = const []}) {
    return Future.syncValue(ddisc.DiscoveryMetricsResponse());
  }

  static Future<netmonx.NetworkMetricsResponse> network({List<httpx.Option> options = const []}) {
    return Future.syncValue(netmonx.NetworkMetricsResponse());
  }

  static Future<torrentx.TorrentInfoResponse> torrentinfo(String id, {List<httpx.Option> options = const []}) {
    return Future.syncValue(torrentx.TorrentInfoResponse());
  }
}
