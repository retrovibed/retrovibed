import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;

import 'package:retrovibed/media/api.dart' as api;
import 'package:retrovibed/media/api.scope.dart' as api;

class DownloadDisplay extends StatefulWidget {
  final api.Download current;
  final List<Widget> trailing;
  final Future<void> Function()? onReset;
  final Future<void> Function()? onDelete;
  final Future<void> Function(api.Download)? onVerify;
  const DownloadDisplay(
    this.current, {
    super.key,
    this.onReset,
    this.onDelete,
    this.onVerify,
    this.trailing = const [],
  });

  static Widget fromID(
    String id, {
    Key? key,
    List<Widget> trailing = const [],
    Future<void> Function()? onReset,
    Future<void> Function()? onDelete,
    Future<void> Function(api.Download)? onVerify,
  }) {
    return Builder(
      key: key,
      builder: (context) {
        return FutureBuilder<api.Download>(
          initialData: api.Download.create(),
          // an id with no backing record (e.g. deleted between load and
          // fetch) resolves to an empty Download rather than an error, and
          // the display renders disabled.
          future: context.apimedia.discovered
              .get(
                id,
                options: [context.authz.meta.request],
              )
              .then((v) => v.download)
              .catchError((_) => api.Download(), test: httpx.ErrorsTest.err404),
          builder: (BuildContext ctx, AsyncSnapshot<api.Download> snapshot) {
            return ds.loading.Guard(
              loading: !(snapshot.hasData || snapshot.hasError),
              cause: ds.errors.cause.maybe(snapshot.error),
              DownloadDisplay(
                snapshot.data ?? api.Download(),
                trailing: trailing,
                onReset: onReset,
                onDelete: onDelete,
                onVerify: onVerify,
              ),
            );
          },
        );
      },
    );
  }

  @override
  State<DownloadDisplay> createState() => _DownloadDisplayState();
}

class _DownloadDisplayState extends State<DownloadDisplay>
    with ds.Stateful<DownloadDisplay>, ds.LoadingState<DownloadDisplay> {
  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final current = widget.current;

    return Opacity(
      opacity: current.hasMedia() ? 1.0 : 0.4,
      child: IgnorePointer(
        ignoring: !current.hasMedia(),
        child: forms.Container(
          padding: defaults.padding,
          margin: defaults.margin.copyWith(bottom: 0),
          cause: cause,
          Column(
            mainAxisSize: MainAxisSize.min,
            mainAxisAlignment: MainAxisAlignment.start,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              forms.Field(
                label: Text("id"),
                input: Text(
                  current.media.id,
                  overflow: TextOverflow.ellipsis,
                  maxLines: 1,
                ),
                trailing: [
                  if (widget.onVerify != null)
                    ds.LoadingIconButton(
                      onPressed: () => widget.onVerify!(current).catchError((c) {
                        setState(() {
                          cause = ds.errors.cause.unknown(c, onTap: () => this.cause = ds.Cause.zero);
                        });
                      }),
                      tooltip: "verify data",
                      icon: Icon(Icons.fact_check),
                    ),
                  if (widget.onReset != null)
                    ds.LoadingIconButton.refresh(
                      onPressed: () => widget.onReset!().catchError((c) {
                        setState(() {
                          cause = ds.errors.cause.unknown(c, onTap: () => this.cause = ds.Cause.zero);
                        });
                      }),
                      tooltip: "clear data from disk keeps metadata",
                    ),
                  if (widget.onDelete != null)
                    ds.LoadingIconButton.delete(
                      color: defaults.danger,
                      onPressed: () => widget.onDelete!().catchError((c) {
                        setState(() {
                          cause = ds.errors.cause.unknown(c, onTap: () => this.cause = ds.Cause.zero);
                        });
                      }),
                      tooltip: "permanently delete this media",
                    ),
                ],
              ),
              forms.Field(
                label: Text("description"),
                input: Text(current.media.description),
              ),
              forms.Field(
                label: Text("mimetype"),
                input: Text(current.media.mimetype),
              ),
              forms.Field(label: Text("path"), input: Text(current.path)),
              forms.Field(label: Text("bytes"), input: ds.Bytes(current.bytes)),
              forms.Field(
                label: Text("paused"),
                input: ds.Timestamp.iso8601(current.pausedAt),
              ),
              Transform.translate(
                child: forms.Checkbox(
                  Text("distributing"),
                  value: current.distributing,
                ),
                offset: Offset(-10.0, 0.0),
              ),
              ...widget.trailing,
            ],
          ),
        ),
      ),
    );
  }
}
