import 'dart:math' as math;
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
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
        spacing: defaults.spacing / 4,
        children: uploads.map((u) => _UploadRow(u, key: ValueKey(u.$1))).toList(),
      ),
    );
  }
}

class _UploadRow extends StatefulWidget {
  final httpx.UploadProgress upload;
  const _UploadRow(this.upload, {super.key});

  @override
  State<_UploadRow> createState() => _UploadRowState();
}

class _UploadRowState extends State<_UploadRow> {
  // minimum period between rate updates.
  static const Duration _rateInterval = Duration(seconds: 1);

  // transfer rate in bytes per second, derived from successive progress events.
  int _rate = 0;
  DateTime _sampled = DateTime.now();
  int _sampledBytes = 0;

  @override
  void initState() {
    super.initState();
    _sampledBytes = widget.upload.$4;
  }

  @override
  void didUpdateWidget(_UploadRow oldWidget) {
    super.didUpdateWidget(oldWidget);
    final now = DateTime.now();
    final elapsed = now.difference(_sampled);
    if (elapsed < _rateInterval) return;

    final uploaded = widget.upload.$4;
    _rate = math.max(
      0,
      ((uploaded - _sampledBytes) * Duration.microsecondsPerSecond / elapsed.inMicroseconds).round(),
    );
    _sampled = now;
    _sampledBytes = uploaded;
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final (id, name, mimetype, uploaded, total, cancel) = widget.upload;
    final completed = total != httpx.unknownFileSize && uploaded >= total;

    return ds.transfers.Row(
      name: name,
      percentage: total == httpx.unknownFileSize
          ? null
          : ds.transfers.percentage(uploaded.toDouble(), total.toDouble()),
      // a finished upload is no longer moving bytes.
      rate: completed ? 0 : _rate,
      help: ds.Hint.multiline([
        Text("An active upload showing progress, transfer rate, and completion percentage."),
        ds.HelpLabelled(
          label: Text("cancel"),
          description: Text("abort the upload"),
        ),
        ds.HelpLabelled(
          label: Text("check"),
          description: Text("clear the completed upload from the list"),
        ),
      ]),
      trailing: [
        if (completed)
          ds.Help(
            IconButton(
              icon: Icon(Icons.check, color: defaults.success),
              onPressed: () => context.uploading.remove(id),
            ),
            ds.Hint(Text("clear the upload from the list")),
          )
        else
          ds.Help(
            IconButton(
              icon: Icon(Icons.cancel_outlined),
              onPressed: () {
                cancel();
                context.uploading.remove(id);
              },
            ),
            ds.Hint(Text("cancel the upload")),
          ),
      ],
    );
  }
}
