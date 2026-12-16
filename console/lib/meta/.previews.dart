import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/designkit.dart' as ds;

@Preview(name: 'Upload Row')
Widget available() {
  return meta.UploadScope(
    initial: [
      ("00000000-0000-0000-0000-000000000001", "example.1.txt", "3", 50, 100, () {}),
      ("00000000-0000-0000-0000-000000000002", "example.2.txt", "3", 98, 100, () {}),
    ],
    meta.TransfersRow(),
  );
}
