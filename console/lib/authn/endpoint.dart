import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/meta.dart' as meta;

// Carries a caller-supplied daemon target down the tree. Unlike
// meta.EndpointAuto this never discovers/creates/registers a daemon and
// never mutates the app's global active host (httpx.set) - it just exposes
// whatever ValueNotifier<Daemon> it's given to descendants.
class Endpoint extends InheritedWidget {
  final ValueNotifier<meta.Daemon> _endpoint;

  meta.Daemon get current => _endpoint.value;
  ValueNotifier<meta.Daemon> get watch => _endpoint;
  const Endpoint(
    Widget child, {
    Key? key,
    required ValueNotifier<meta.Daemon> endpoint,
  }) : _endpoint = endpoint,
       super(key: key, child: child);

  // the local daemon with no child, returned when there is no Endpoint ancestor.
  Endpoint.zero({Key? key})
    : _endpoint = ValueNotifier<meta.Daemon>(meta.daemons.zero()),
      super(key: key, child: const SizedBox.shrink());

  @override
  bool updateShouldNotify(Endpoint old) => _endpoint.value != old._endpoint.value;
}

extension EndpointContext on BuildContext {
  // the nearest Endpoint, or a zero Endpoint holding the local daemon when there is none.
  Endpoint get endpoint => getInheritedWidgetOfExactType<Endpoint>() ?? Endpoint.zero();
}
