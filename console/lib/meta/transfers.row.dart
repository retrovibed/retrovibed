import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/mimex.dart' as mimex;
import 'uploads.scope.dart';

// an inline strip of transfers currently in flight, meant to sit alongside
// things like FileDropWell in a toolbar/leading area rather than as its own screen.
class TransfersRow extends StatelessWidget {
  final EdgeInsets margin;
  final EdgeInsets padding;
  final List<httpx.UploadProgress> static;
  const TransfersRow({
    super.key,
    this.margin = EdgeInsets.zero,
    this.padding = EdgeInsets.zero,
    this.static = const [],
  });

  @override
  Widget build(BuildContext context) {
    final uploads = context.uploading.list;
    if (uploads.isEmpty) return ds.Empty;
    final defaults = ds.Defaults.of(context);

    return ds.Container(
      margin: margin,
      padding: padding,
      Column(
        mainAxisSize: MainAxisSize.min,
        spacing: defaults.spacing / 2,
        children: uploads.map((u) => _UploadChip(u)).toList(),
      ),
    );
  }
}

class _UploadChip extends StatelessWidget {
  final httpx.UploadProgress upload;
  const _UploadChip(this.upload);

  // CircularProgressIndicator throws on NaN/Infinity; treat those as indeterminate.
  static double? _fraction(int uploaded, int total) {
    if (total <= 0 || total == httpx.unknownFileSize) return 0.0;
    return (uploaded / total).clamp(0.0, 1.0);
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);
    final (id, name, mimetype, uploaded, total, cancel) = upload;
    final fraction = _fraction(uploaded, total);
    final completed = total != httpx.unknownFileSize && uploaded >= total;
    final detail = fraction == null
        ? ds.bytesx(uploaded).toIEC600272Format()
        : "${ds.bytesx(uploaded).toIEC600272().toStringAsFixed(0)} / ${ds.bytesx(total).toIEC600272Format()}";

    return ds.Container(
      key: ValueKey(id),
      padding: EdgeInsets.symmetric(horizontal: defaults.spacing, vertical: 4.0),
      decoration: BoxDecoration(
        borderRadius: defaults.borderRadius,
        border: Border.all(color: theme.dividerColor),
      ),
      Row(
        spacing: defaults.spacing,
        mainAxisSize: MainAxisSize.max,
        children: [
          ds.Debug.pink(ds.transfers.Icon(icon: ds.Empty, percentage: fraction ?? 0.0)),
          ds.Debug.green(ds.Icon(Icon(mimex.icon(mimetype)))),
          Expanded(child: ds.Debug.blue(Text(name, overflow: TextOverflow.ellipsis, maxLines: 1))),
          ds.Debug.white(Text(detail, maxLines: 1)),
          if (completed)
            // ds.Help(
            //   IconButton(
            //     icon: const ds.Icon(Icon(Icons.close)),
            //     visualDensity: VisualDensity.compact,
            //     onPressed: () => context.uploading.remove(id),
            //   ),
            //   ds.Hint(Text("clear the upload from the list")),
            // )
            ds.LoadingIconButton(
              icon: const ds.Icon(
                Icon(Icons.close),
                help: ds.Hint(Text("clear the upload from the list")),
              ),
              onPressed: () async {
                () => context.uploading.remove(id);
              },
            )
          else
            ds.LoadingIconButton(
              icon: const ds.Icon(
                Icon(Icons.cancel_outlined),
                help: ds.Hint(Text("cancel the upload")),
              ),
              onPressed: () async {
                cancel();
                context.uploading.remove(id);
              },
            ),
        ],
      ),
    );
  }
}
