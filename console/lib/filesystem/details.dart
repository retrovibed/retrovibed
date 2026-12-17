import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/storage.dart' as storage;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart' as api;
import 'api.scope.dart';
import 'button.file.move.dart';

// deleting a directory deletes what it holds, which is not recoverable from this screen,
// so the user is told before it happens rather than after.
Future<void> confirmremove(
  BuildContext context,
  media.Media current, {
  required api.FnFilesystemDelete apiremove,
  required void Function(media.Media? upd) onChange,
}) {
  return ds.modals.asyncfn<void>(
    context,
    ds.Confirmation.dangerous(
      content: Text(
        current.mimetype == mimex.directory
            ? "Delete ${current.description}? Everything inside it is removed from your library too."
            : "Are you sure you want to permanently delete ${current.description}?",
      ),
      onConfirm: (ctx) => httpx
          .withRetry(
            () => apiremove(current.id, options: [ctx.authz.meta.request]),
          )
          .then((_) => onChange(null)),
    ),
  );
}

// a directory is only a container, so it carries its type and the general actions; files
// add the metadata the listing row has no room for.
class FilesystemDetails extends StatelessWidget {
  final media.Media current;
  // null signals the entry was removed.
  final void Function(media.Media? upd) onChange;

  const FilesystemDetails(
    this.current, {
    super.key,
    required this.onChange,
  });

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    // resolved here, the confirmation modal sits outside of any scope above context.
    final apiremove = context.apifilesystem.delete;
    final directory = current.mimetype == mimex.directory;

    return forms.Container(
      padding: defaults.padding,
      margin: defaults.margin.copyWith(bottom: 0),
      Column(
        mainAxisSize: MainAxisSize.min,
        mainAxisAlignment: MainAxisAlignment.start,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          forms.Field(
            label: const Text("type"),
            input: Text(current.mimetype),
            trailing: [
              // a directory has no content of its own to fetch.
              if (!directory) ...[
                storage.SeedButton(
                  current.encryptionSeed,
                  // the seed keys the archived copy, so it is fixed once archival has started.
                  onChange: !uuidx.isMin(uuidx.fromString(current.archiveId))
                      ? null
                      : (v) {
                          httpx
                              .withRetry(
                                () => context.apimedia.media.update(
                                  current.id,
                                  current..encryptionSeed = v.id,
                                  options: [context.authz.meta.request],
                                ),
                              )
                              .then((resp) {
                                onChange(resp.media);
                              });
                        },
                ),
                media.ButtonArchive(current: current, onChange: onChange),
                ds.LoadingIconButton(
                  onPressed: media.DownloadAction(context, current),
                  icon: const Icon(Icons.download),
                  tooltip: "download",
                  help: ds.Hint(const Text("download this file to your downloads folder")),
                ),
              ],
              ButtonFileMove(current: current, onChange: onChange),
              ds.LoadingIconButton.delete(
                color: defaults.danger,
                onPressed: () => confirmremove(context, current, apiremove: apiremove, onChange: onChange),
                tooltip: "permanently delete",
                help: ds.Hint(
                  Text(
                    directory
                        ? "permanently delete this directory and everything inside it"
                        : "permanently delete this file from your library",
                  ),
                ),
              ),
            ],
          ),
          if (!directory) ...[
            forms.Field(
              label: const Text("id"),
              input: Text(current.id, overflow: TextOverflow.ellipsis, maxLines: 1),
            ),
            forms.Field(label: const Text("created"), input: ds.Timestamp.iso8601(current.createdAt)),
            forms.Field(label: const Text("updated"), input: ds.Timestamp.iso8601(current.updatedAt)),
            forms.Field(
              label: const Text("encryption seed"),
              input: ds.Copyable(
                Text(current.encryptionSeed, overflow: TextOverflow.ellipsis, maxLines: 1),
                help: ds.Hint(const Text("copy encryption seed to clipboard")),
                onPressed: ds.Copyable.copy(current.encryptionSeed),
              ),
            ),
          ],
        ],
      ),
    );
  }
}
