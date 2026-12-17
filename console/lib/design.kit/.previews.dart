import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/designkit.dart' as ds;

@Preview(name: 'Search Tray')
Widget searchtrays() {
  return Column(
    children: [
      ds.SearchTray(
        current: ds.Int64(0),
        empty: false,
        onSubmitted: (i) async {
          print("search tray: ${i}");
        },
        next: (i) => print("search tray next: ${i}"),
      ),
      ds.SearchTray(
        current: ds.Int64(0),
        disabled: true,
        empty: false,
        next: (i) => print("search tray next: ${i}"),
        onSubmitted: (i) async {
          print("search tray disabled: ${i}");
        },
      ),
    ],
  );
}
