import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/media.dart' as media;
import 'magnet.links.dart';

Future<List<media.Download>> addMagnetLinks(BuildContext context) {
  final completer = Completer<List<media.Download>>();
  // resolved here, the modal sits outside of any scope above context.
  final api = context.apimedia.discovered;
  ds.modals.push(
    context,
    MagnetDownloads(
      onSubmitted: (magnets) {
        final pending = magnets.map(
          (v) => api
              .magnet(
                media.MagnetCreateRequest(uri: v),
                options: [context.authz.meta.request],
              )
              .then((created) {
                return api.download(
                  created.download.media.id,
                  options: [context.authz.meta.request],
                );
              }),
        );
        return Future.wait(pending, eagerError: true)
            .then((v) {
              ds.modals.of(context)?.reset();
              completer.complete(v.map((v) => v.download).toList());
            })
            .catchError((cause) {
              completer.completeError(cause);
            });
      },
    ),
  );
  return completer.future;
}

PopupMenuEntry<String> MenuItemDownloadMagnet(BuildContext context, Function(Future<List<media.Download>>) onDownload) {
  return PopupMenuItem<String>(
    child: ds.LoadingListTile(
      leading: const Icon(Icons.link),
      title: const Text("Download Magnet"),
      onPressed: () => onDownload(addMagnetLinks(context)),
    ),
  );
}
