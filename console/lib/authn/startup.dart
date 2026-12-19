import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/retrovibed.dart' as retro;
import 'api.dart' as api;

/// makes sure the device has credentials and a running daemon before showing the child.
/// a device without credentials becomes a guest.
class Startup extends StatefulWidget {
  final Widget child;
  final Future<bool> Function() checkkey;
  final Future<void> Function() guest;
  final String Function() publicKey;
  final Future<void> Function() daemon;

  const Startup(
    this.child, {
    super.key,
    this.checkkey = api.checkkey,
    this.guest = retro.guest,
    this.publicKey = retro.public_key,
    this.daemon = api.startdaemon,
  });

  @override
  State<Startup> createState() => _StartupState();
}

class _StartupState extends State<Startup> with ds.Stateful, ds.LoadingState {
  bool _ready = false;

  @override
  void initState() {
    super.initState();
    _start();
  }

  void _retry() {
    setState(() {
      loading = true;
      cause = ds.Cause.zero;
    });
    _start();
  }

  Future<void> _start() async {
    try {
      if (!await widget.checkkey()) {
        await widget.guest().catchError((Object e) {
          // a concurrent caller may have created the identity first.
          if (widget.publicKey().isEmpty) throw e;
        });
      }

      await widget.daemon();
      setState(() {
        loading = false;
        _ready = true;
      });
    } catch (e) {
      setState(() {
        loading = false;
        cause = ds.errors.cause.unknown(e, onTap: _retry);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_ready) return widget.child;

    return ds.loading.Boundary(
      loading: loading,
      cause: cause,
      origin: 'Startup',
      // the loading and error overlays cover the child's size, so it must fill the space.
      const SizedBox.expand(),
    );
  }
}
