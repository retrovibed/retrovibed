import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/downloads.dart' as downloads;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/torrentx/display.dart' as torrentx;

class MediaDownloadAccordian extends StatelessWidget {
  final String torrentId;
  final String description;
  final void Function()? onReset;

  const MediaDownloadAccordian({
    super.key,
    required this.torrentId,
    required this.description,
    this.onReset,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    // resolved here, modals below sit outside of any scope above context.
    final api = context.apimedia.discovered;
    return ds.Container(
      decoration: BoxDecoration(color: theme.colorScheme.surface),
      ds.Accordion(
        expanded: true,
        description: Text("source details"),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            downloads.DownloadDisplay.fromID(
              torrentId,
              onVerify: (download) => ds.modals.asyncfn(
                context,
                (completion) => ds.Confirmation.yesNo(
                  content: Text(
                    "Are you sure you want to verify $description?",
                  ),
                  onConfirm: (ctx) {
                    api
                        .update(
                          torrentId,
                          download..verifyAt = DateTime.now().toUtc().toIso8601String(),
                          options: [ctx.authz.meta.request],
                        )
                        .then((_) => completion.complete())
                        .catchError((cause) {
                          completion.completeError(cause);
                        });
                  },
                  onCancel: (_) => completion.complete(),
                ),
              ),
              onReset: () => ds.modals.asyncfn(context, (completion) {
                return ds.Confirmation.yesNo(
                  content: Text(
                    "Are you sure you want to reset $description?",
                  ),
                  onConfirm: (ctx) {
                    api
                        .reset(
                          torrentId,
                          options: [ctx.authz.meta.request],
                        )
                        .then((_) {
                          onReset?.call();
                          completion.complete();
                        })
                        .catchError((cause) {
                          completion.completeError(cause);
                        });
                  },
                  onCancel: (_) => completion.complete(),
                );
              }),
            ),
            torrentx.TorrentDisplay.fromID(
              torrentId,
            ),
          ],
        ),
      ),
    );
  }
}
