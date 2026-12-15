import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';

import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/media/api.dev.dart' as apidev;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/meta.dart' as meta;
import 'available.list.dart';
import 'downloading.scope.dart';

@Preview(name: 'Available Downloads')
Widget available() {
  return DownloadingScope(
    meta.UploadScope(
      AvailableList(
        StreamController<media.Download>.broadcast(),
        search:
            (
              media.DownloadSearchRequest req, {
              List<Future<httpx.Request> Function(httpx.Request request)> options = const [],
            }) => Future.value(apidev.DownloadNamespace(0).search(5)),
      ),
    ),
  );
}
