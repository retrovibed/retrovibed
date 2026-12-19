import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import './api.scope.dart' as api;
import './media.pb.dart';
import './preview.unsupported.dart';

// reads the head of the file rather than the whole thing. the daemon serves Range because
// blockcache.File seeks, so this pulls one block from cloud storage instead of hydrating
// the entire object to show the first screenful.
class PreviewText extends StatefulWidget {
  static const int limit = 64 * 1024;

  final Media current;

  const PreviewText({
    super.key,
    required this.current,
  });

  @override
  State<StatefulWidget> createState() => _PreviewText();
}

class _PreviewText extends State<PreviewText> with ds.Stateful, ds.LoadingState {
  bool _truncated = false;
  String _content = "";

  @override
  void initState() {
    super.initState();
    ds.postframe(read);
  }

  Future<void> read() {
    return httpx
        .withRetry(
          () => context.apimedia.media.download(
            widget.current.id,
            options: [
              httpx.Request.header("Range", "bytes=0-${PreviewText.limit - 1}"),
              context.authz.meta.request,
            ],
          ),
        )
        .then((v) => v.stream.bytesToString())
        .then((body) {
          setState(() {
            _content = body;
            // a full read means the file is at least this long, so the reader is looking
            // at a head rather than the document.
            _truncated = body.length >= PreviewText.limit;
            loading = false;
          });
        })
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unauthorized(cause, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        }, test: httpx.ErrorsTest.unauthorized)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final theme = Theme.of(context);

    return ds.loading.Guard(
      cause: cause,
      loading: loading,
      Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Padding(
            padding: defaults.padding,
            child: SelectableText(
              _content,
              style: theme.textTheme.bodySmall?.copyWith(fontFamily: "monospace"),
            ),
          ),
          Visibility(
            visible: _truncated,
            child: PreviewUnsupported(
              current: widget.current,
              description: const Text("preview truncated, download to read the rest"),
            ),
          ),
        ],
      ),
    );
  }
}
