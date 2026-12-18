import 'dart:io';
import 'package:material_ui/material_ui.dart';
import 'package:path/path.dart' as path;
import 'package:retrovibed/caching.dart' as caching;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/media/api.dart' as api;

// host:port, port matches the daemon default --torrent-port.
const String autopeer = 'distribution.retrovibe.space:10000';

const Duration _ttl = Duration(minutes: 10);

final caching.Dir _autopeers = caching.newFSCache(path.join(caching.global().cache, 'autopeers'));

/// resolves the autopeers (default peers) to "ip:port" strings the daemon's tune endpoint accepts.
/// results are cached on disk for 10 minutes. resolution failures yield no peers
/// (and are not cached) so tuning still works offline and retries next call.
Future<List<String>> autopeers() async {
  final Map<String, dynamic> hit = _autopeers.maybe<Map<String, dynamic>>(autopeer, () => <String, dynamic>{});
  final DateTime? expires = DateTime.tryParse(hit['expires'] as String? ?? '');
  if (expires != null && expires.isAfter(DateTime.now())) {
    return (hit['peers'] as List).cast<String>();
  }

  final Uri uri = Uri.parse('tcp://$autopeer'); // splits host and port
  try {
    final List<String> peers = (await InternetAddress.lookup(uri.host))
        .map((a) => a.type == InternetAddressType.IPv6 ? '[${a.address}]:${uri.port}' : '${a.address}:${uri.port}')
        .toList();
    _autopeers.write(autopeer, <String, dynamic>{
      'expires': DateTime.now().add(_ttl).toIso8601String(),
      'peers': peers,
    });
    return peers;
  } on SocketException {
    return const <String>[];
  }
}

/// best-effort: offers the autopeers to download [id]. failures are logged, never thrown,
/// so a failed tune can't fail the download that triggered it.
Future<void> autotunepeers(String id, {List<httpx.Option> options = const []}) {
  return autopeers()
      .then((List<String> peers) => api.discovered.tune(id, api.DownloadTuneRequest(peers: peers), options: options))
      .then((_) {})
      .catchError((Object e) => debugPrint('default peer tune failed: $e'));
}
