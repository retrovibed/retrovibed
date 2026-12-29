import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/design.kit/file.drop.well.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/mimex.dart' as mimex;
import 'api.dart' as api;
import 'api.scope.dart' as api;
import 'search.state.dart' show MediaSearchState;

Future<void> uploadfiles(
  BuildContext context,
  ValueNotifier<MediaSearchState> search, {
  List<String> mimetypes = const [],
}) {
  final apiupload = context.apimedia.media.upload;
  final progress = context.uploading.progress;
  final messenger = ScaffoldMessenger.of(context);
  return FileDropWell.files(mimetypes: mimetypes).then((evt) {
    return Future.wait(
      evt.files.map((c) {
        final abort = Completer<void>();
        return api.media
            .uploadable(c.path, c.name, c.mimeType!, progress: progress, abort: abort)
            .then((v) {
              return apiupload(
                (method, url) => http.AbortableMultipartRequest(method, url, abortTrigger: abort.future)..files.add(v),
              );
            })
            .catchError((_) => api.MediaUploadResponse(), test: httpx.ErrorsTest.aborted)
            .catchError((cause) {
              debugPrint("unable to upload ${c.name}: $cause");
              messenger.showSnackBar(SnackBar(content: Text("unable to upload ${c.name}")));
              return api.MediaUploadResponse();
            });
      }),
    ).then((_) {
      final freshNext = search.value.next.clone();
      search.value = MediaSearchState(next: freshNext, count: search.value.count);
    });
  });
}

PopupMenuEntry<String> MenuItemUploadFiles(
  BuildContext context,
  ValueNotifier<MediaSearchState> search,
) {
  return PopupMenuItem<String>(
    child: ValueListenableBuilder<MediaSearchState>(
      valueListenable: search,
      builder: (context, state, _) => ds.LoadingListTile(
        leading: const Icon(Icons.file_upload_outlined),
        title: Text("Upload ${mimex.CategoryOptionsLabel.text(state.next.mimetypes)}"),
        onPressed: () => uploadfiles(
          context,
          search,
          mimetypes: state.next.mimetypes,
        ),
      ),
    ),
  );
}
