import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'api.dev.dart' as apifake;

Future<meta.Daemon> _select(BuildContext context, meta.Daemon daemon) => Future.value(daemon);

// the search results list is the fake daemons api's three daemons, the selected one is hidden.
// isLocalDevice is faked, the real one reaches into the native library via ffi.
@Preview(name: 'Daemon Dropdown')
Widget daemonDropdown() {
  return meta.RetroFFIScope(
    daemons: meta.RetroAPI(isLocalDevice: (d) => false),
    child: meta.ScopeMeta.fake(
      Material(
        child: meta.DaemonDropdown(
          library: ValueNotifier(apifake.data.daemon()..description = 'selected daemon'),
          onSelect: _select,
        ),
      ),
    ),
  );
}

@Preview(name: 'Daemon Dropdown - readonly')
Widget daemonDropdownReadonly() {
  return meta.RetroFFIScope(
    daemons: meta.RetroAPI(isLocalDevice: (d) => false),
    child: meta.ScopeMeta.fake(
      Material(
        child: meta.DaemonDropdown(
          library: ValueNotifier(apifake.data.daemon()..description = 'selected daemon'),
          readonly: true,
          onSelect: _select,
        ),
      ),
    ),
  );
}

@Preview(name: 'Upload Row')
Widget available() {
  return meta.UploadScope(
    initial: [
      ("00000000-0000-0000-0000-000000000001", "example.1.txt", "3", 50, 100, () {}),
      ("00000000-0000-0000-0000-000000000002", "example.2.txt", "3", 98, 100, () {}),
      ("00000000-0000-0000-0000-000000000003", "example.3.txt", "3", 100, 100, () {}),
      ("00000000-0000-0000-0000-000000000004", "unknown.size.txt", "3", 10, httpx.unknownFileSize, () {}),
    ],
    meta.TransfersRow(),
  );
}
