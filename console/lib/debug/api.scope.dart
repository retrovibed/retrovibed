import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/ddisc/api.dart' as ddisc;
import 'package:retrovibed/dhtx/api.dart' as dhtx;
import 'package:retrovibed/netmonx/api.dart' as netmonx;
import 'package:retrovibed/torrentx/api.dart' as torrentx;
import 'api.dev.dart' as apifake;

class APIDiagnostics {
  final torrentx.FnTorrentDiagnostics torrent;
  final dhtx.FnDHTDiagnostics dht;
  final ddisc.FnDiscoveryDiagnostics discovery;
  final netmonx.FnNetworkDiagnostics network;
  final torrentx.FnTorrentInfo torrentinfo;

  const APIDiagnostics({
    this.torrent = torrentx.diagnostics.get,
    this.dht = dhtx.diagnostics.get,
    this.discovery = ddisc.diagnostics.get,
    this.network = netmonx.network.get,
    this.torrentinfo = torrentx.info.get,
  });

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIDiagnostics.fake({
    this.torrent = apifake.diagnostics.torrent,
    this.dht = apifake.diagnostics.dht,
    this.discovery = apifake.diagnostics.discovery,
    this.network = apifake.diagnostics.network,
    this.torrentinfo = apifake.diagnostics.torrentinfo,
  });
}

class ScopeDiagnostics extends InheritedWidget {
  static const ScopeDiagnostics real = ScopeDiagnostics(api: APIDiagnostics(), child: SizedBox());
  final APIDiagnostics api;

  const ScopeDiagnostics({required this.api, required super.child, super.key});

  // faked unless overridden:
  //   ScopeDiagnostics.fake(MeteredDetails(), diagnostics: APIDiagnostics.fake(network: _mock))
  factory ScopeDiagnostics.fake(
    Widget child, {
    Key? key,
    APIDiagnostics diagnostics = const APIDiagnostics.fake(),
  }) {
    return ScopeDiagnostics(key: key, api: diagnostics, child: child);
  }

  @override
  bool updateShouldNotify(ScopeDiagnostics old) => false;
}

extension APIDiagnosticsContext on BuildContext {
  // the nearest ScopeDiagnostics, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  APIDiagnostics get apidiagnostics =>
      getInheritedWidgetOfExactType<ScopeDiagnostics>()?.api ?? ScopeDiagnostics.real.api;
}
