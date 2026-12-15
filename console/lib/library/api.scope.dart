import 'package:material_ui/material_ui.dart';
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class Recent {
  final apid.FnRecent latest;
  final apid.FnRecentTombstone tombstone;
  const Recent({
    this.latest = apid.recent.latest,
    this.tombstone = apid.recent.delete,
  });
}

class Endpoints {
  final Recent recent;

  const Endpoints({
    this.recent = const Recent(),
  });
}

class EndpointsScope extends InheritedWidget {
  static final EndpointsScope real = EndpointsScope(api: Endpoints(), child: const SizedBox());
  final Endpoints api;

  const EndpointsScope({required this.api, required super.child, super.key});

  factory EndpointsScope.faked({required Widget child, Key? key}) {
    return EndpointsScope(
      key: key,
      child: child,
      api: Endpoints(
        recent: Recent(
          latest: apifake.recent.faked.latest,
          tombstone: apifake.recent.faked.tombstone,
        ),
      ),
    );
  }

  @override
  bool updateShouldNotify(EndpointsScope old) => false;
}

extension LibraryAPIContext on BuildContext {
  Endpoints get library => getInheritedWidgetOfExactType<EndpointsScope>()?.api ?? EndpointsScope.real.api;
}
