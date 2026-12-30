import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/ddisc/api.scope.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart' as api;
import 'content.detail.dart';
import 'content.typography.dart';

// a published content table row. delisting is only offered when onDelete is provided.
class ContentRow extends StatelessWidget {
  final api.Community community;
  final api.PublishedContent item;
  final Future<void> Function(api.PublishedContent)? onDelete;

  const ContentRow({super.key, required this.community, required this.item, this.onDelete});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return ds.TableRow.single(
      key: ValueKey(item.id),
      ContentTypography(
        item.title.isNotEmpty ? item.title : item.id,
        mimetype: item.mimetype,
        subtitle: [
          ds.Bytes(item.bytes),
          Text(" "),
          ds.Timestamp.iso8601(item.publishedAt, leading: Text('published')),
        ],
        trailing: [
          if (item.archivedId != uuidx.min())
            ds.LoadingIconButton(
              icon: Icon(Icons.archive, color: theme.colorScheme.primary),
              disabled: true,
              onPressed: ds.fnAsyncNoop,
            ),
          ds.transfers.Button(
            tooltip: 'download',
            percentage: (d) => d.bytes.toInt() > 0 ? d.downloaded.toInt() / d.bytes.toInt() : 0.0,
            // the discovery recorded for published content shares its id.
            onPressed: () => context.apiddisc
                .download(item.id, options: [context.authz.meta.request])
                .then((r) {
                  // the default peers only serve the content of hosted communities.
                  if ((Uri.tryParse(community.url)?.host ?? '').endsWith('.community.retrovibe.space')) {
                    context.downloading.autopeer(r.download.media.id, options: [context.authz.meta.request]);
                  }
                  return r.download;
                })
                .catchError((e, s) {
                  throw ds.errors.http.auto(e, trace: s);
                }, test: httpx.ErrorsTest.httpauto),
          ),
          if (onDelete != null)
            ds.LoadingIconButton.delete(
              tooltip: 'delete',
              onPressed: () => ds.modals.asyncfn(
                context,
                ds.Confirmation.dangerous(
                  content: Text(
                    'Are you sure you want to delist "${item.title.isNotEmpty ? item.title : item.id}"?',
                  ),
                  onConfirm: (_) => onDelete!(item),
                ),
              ),
            ),
        ],
      ),
      expanded: SizedBox(
        width: double.infinity,
        child: ds.Container(
          padding: defaults.padding,
          PublishedContentDetail(item: item),
        ),
      ),
    );
  }
}
