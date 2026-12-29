import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:desktop_drop/desktop_drop.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/wireguard.dart';
import 'package:retrovibed/wireguard/api.dev.dart' as wireguardfake;
import 'wireguard.setup.dart';

Widget wrapper(Widget child) {
  return MaterialApp(home: Material(child: child));
}

// presses the drop well once mounted.
class _Pressed extends StatefulWidget {
  final Widget child;
  const _Pressed(this.child);

  @override
  State<_Pressed> createState() => _PressedState();
}

class _PressedState extends State<_Pressed> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) context.visitChildElements(_press);
    });
  }

  void _press(Element e) {
    final w = e.widget;
    if (w is IconButton) return w.onPressed?.call();
    e.visitChildElements(_press);
  }

  @override
  Widget build(BuildContext context) => widget.child;
}

Widget _setup() => WireguardSetup(onDone: () => print('wireguard setup: done'));

// the setup with a file already picked from the provided picker.
Widget _picked(ds.FnFilePicker pick) => ds.ScopeFilePicker(_Pressed(_setup()), pick: pick);

Widget _wireguard(APIWireguard api, {Widget? child}) {
  return authn.AuthzCache<authn.AuthzMeta>(
    ScopeWireguard.fake(
      Material(
        child: child ?? _setup(),
      ),
      wireguard: api,
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}

@Preview(name: 'FTUX Wireguard Setup', wrapper: wrapper)
Widget wireguardSetup() {
  return _wireguard(const APIWireguard.fake());
}

// the file picker never returns.
@Preview(name: 'FTUX Wireguard Setup - file picker open', wrapper: wrapper)
Widget wireguardSetupPicking() {
  return _wireguard(
    const APIWireguard.fake(),
    child: _picked(({mimetypes = const [], extensions = const []}) => Completer<ds.FilesEvent>().future),
  );
}

// an upload that stalls after the first 64KiB chunk, 40% of the file.
@Preview(name: 'FTUX Wireguard Setup - loading', wrapper: wrapper)
Widget wireguardSetupLoading() {
  final file = File('${Directory.systemTemp.path}/retrovibed.preview.wireguard.conf')
    ..writeAsBytesSync(Uint8List(160 * 1024));

  return _wireguard(
    APIWireguard.fake(
      upload: (mkreq) => StreamIterator(
        mkreq(http.MultipartRequest('POST', Uri())).files.first.finalize(),
      ).moveNext().then((_) => Completer<WireguardUploadResponse>().future),
    ),
    child: _picked(
      ({mimetypes = const [], extensions = const []}) => Future.value(
        ds.FilesEvent(
          files: [DropItemFile(file.path, name: 'wg.conf', mimeType: 'text/plain')],
        ),
      ),
    ),
  );
}

// add a configuration file, its sent immediately then the response takes a few seconds.
@Preview(name: 'FTUX Wireguard Setup - slow upload', wrapper: wrapper)
Widget wireguardSetupUploading() {
  return _wireguard(
    APIWireguard.fake(
      upload: (mkreq) => mkreq(http.MultipartRequest('POST', Uri())).finalize().drain().then(
        (_) => Future.delayed(const Duration(seconds: 5), () => wireguardfake.wireguard.upload(mkreq)),
      ),
    ),
  );
}

// add a configuration file to see the error, tap it to dismiss.
@Preview(name: 'FTUX Wireguard Setup - upload fails', wrapper: wrapper)
Widget wireguardSetupFailure() {
  return _wireguard(APIWireguard.fake(upload: (mkreq) => Future.error(http.Response('boom', 500))));
}
