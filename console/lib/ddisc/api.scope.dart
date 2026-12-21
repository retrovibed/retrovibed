import 'package:material_ui/material_ui.dart';
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class APIDiscoveryNet {
  final apid.FnDDiscDownload download;
  final apid.FnDDiscWatch watch;
  final apid.FnDDiscLocate locate;

  const APIDiscoveryNet({
    this.download = apid.api.download,
    this.watch = apid.api.watch,
    this.locate = apid.api.locate,
  });

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIDiscoveryNet.fake({
    this.download = apifake.discoverynet.download,
    this.watch = apifake.discoverynet.watch,
    this.locate = apifake.discoverynet.locate,
  });
}

class ScopeDDisc extends InheritedWidget {
  static const ScopeDDisc real = ScopeDDisc(api: APIDiscoveryNet(), child: SizedBox());
  final APIDiscoveryNet api;

  const ScopeDDisc({required this.api, required super.child, super.key});

  // faked unless overridden:
  //   ScopeDDisc.fake(DiscoveredCard(current), ddisc: APIDiscoveryNet.fake(download: _mock))
  factory ScopeDDisc.fake(
    Widget child, {
    Key? key,
    APIDiscoveryNet ddisc = const APIDiscoveryNet.fake(),
  }) {
    return ScopeDDisc(key: key, api: ddisc, child: child);
  }

  @override
  bool updateShouldNotify(ScopeDDisc old) => false;
}

extension APIDDiscContext on BuildContext {
  // the nearest ScopeDDisc, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  APIDiscoveryNet get apiddisc => getInheritedWidgetOfExactType<ScopeDDisc>()?.api ?? ScopeDDisc.real.api;
}
