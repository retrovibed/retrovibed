import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/meta/api.dart' as api;
import 'package:retrovibed/retrovibed.dart' as retro;

bool _notlocal(api.Daemon _) => false;
String _blank() => '';
bool _unmetered() => false;

// overridable seam over the native library, which the static api.daemons and
// retro.* reach via FFI. widget tests swap this out through RetroFFIScope so
// they never need to load libretrovibed.so.
class RetroAPI {
  final bool Function(api.Daemon) isLocalDevice;
  final String Function() username;
  final String Function() publickey;
  final bool Function() metered;

  const RetroAPI({
    this.isLocalDevice = api.daemons.isLocalDevice,
    this.username = retro.username,
    this.publickey = retro.public_key,
    this.metered = retro.metered,
  });

  // never touches the native library.
  const RetroAPI.fake({
    this.isLocalDevice = _notlocal,
    this.username = _blank,
    this.publickey = _blank,
    this.metered = _unmetered,
  });
}

class RetroFFIScope extends InheritedWidget {
  final RetroAPI daemons;

  const RetroFFIScope({
    super.key,
    this.daemons = const RetroAPI(),
    required super.child,
  });

  // falls back to the real implementation when no scope is mounted, so
  // production needs no wiring.
  static RetroAPI of(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<RetroFFIScope>()?.daemons ?? const RetroAPI();

  @override
  bool updateShouldNotify(RetroFFIScope old) => daemons != old.daemons;
}

extension RetroFFIContext on BuildContext {
  RetroAPI get ffiretro => RetroFFIScope.of(this);
}
