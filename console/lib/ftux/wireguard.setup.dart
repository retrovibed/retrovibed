import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/wireguard.dart' as wireguard;

/// Lets the user upload a single wireguard configuration during first time
/// setup. Calls [onDone] once it's uploaded, or when the user continues without one.
class WireguardSetup extends StatefulWidget {
  final VoidCallback onDone;
  const WireguardSetup({super.key, required this.onDone});

  @override
  State<WireguardSetup> createState() => _WireguardSetupState();
}

class _WireguardSetupState extends State<WireguardSetup> with ds.Stateful, ds.LoadingState {
  final StreamController<httpx.UploadProgress> _progress = StreamController<httpx.UploadProgress>();
  double _uploaded = 0.0;

  @override
  void initState() {
    super.initState();
    loading = false;
    _progress.stream.listen((event) {
      setState(() => _uploaded = ds.transfers.percentage(event.$4.toDouble(), event.$5.toDouble()));
    });
  }

  @override
  void dispose() {
    _progress.close();
    super.dispose();
  }

  // only the first file is uploaded; additional configs can be added under settings.
  // resolves once the upload is started, the transfer icon follows it from there.
  Future<Widget?> _upload(ds.FilesEvent v, {StreamSink<httpx.UploadProgress>? progress}) async {
    if (loading) return ds.NullWidget;
    final auth = [context.authz.meta.request];
    final c = v.files.first;
    setState(() {
      loading = true;
      _uploaded = 0.0;
    });
    wireguard.wireguard
        .uploadable(c.path, c.name, c.mimeType!, progress: _progress.sink)
        .then((f) => context.apiwireguard.upload((req) => req..files.add(f)))
        .then((r) => context.apiwireguard.touch(r.wireguard.id, r.wireguard.nettype, options: auth))
        .then((_) => widget.onDone())
        .catchError((c) {
          cause = ds.errors.cause.unknown(c, onTap: () => this.cause = ds.Cause.zero);
        })
        .whenComplete(() => setState(() => loading = false));

    return ds.NullWidget;
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return ds.Container(
      padding: defaults.padding,
      margin: defaults.margin,
      constraints: const BoxConstraints(maxWidth: 512),
      Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: defaults.spacing,
        children: [
          Text("VPN - WireGuard", style: theme.textTheme.titleMedium),
          const Text("Optionally secure your privacy by routing traffic through a WireGuard VPN"),
          Text(
            "You can skip this and set it up later under Settings → VPN - WireGuard.",
            style: theme.textTheme.bodySmall,
          ),
          const Divider(),
          ds.errors.Boundary(
            cause: cause,
            // fixed height: the drop well needs bounded constraints and the
            // ftux overlay is wrapped in a scroll view. full width: the well
            // otherwise shrinks to its spinner while the file picker is open.
            SizedBox(
              width: double.infinity,
              height: 200,
              child: AbsorbPointer(
                absorbing: loading,
                child: ds.FileDropWell(
                  _upload,
                  mimetypes: const [mimex.text.plain],
                  child: ds.FileDropWell.textual("drop a wireguard configuration file"),
                  shape: RoundedRectangleBorder(borderRadius: defaults.borderRadius),
                ),
              ),
            ),
          ),
          Row(
            spacing: defaults.spacing,
            children: [
              if (loading)
                ds.transfers.Icon(
                  tooltip: 'uploading',
                  icon: const Icon(Icons.upload, size: 16),
                  percentage: _uploaded,
                ),
              const Spacer(),
              ds.LoadingButton(const Text('Continue'), disabled: loading, onPressed: () async => widget.onDone()),
            ],
          ),
        ],
      ),
    );
  }
}
