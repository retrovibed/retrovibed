import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/storage.dart' as storage;
import './api.dart' as api;
import './api.scope.dart';

class FeedRow extends StatefulWidget {
  final api.Feed current;
  final Function(api.Feed?)? onChange;
  FeedRow({super.key, api.Feed? current, this.onChange})
    : current = current ?? (api.Feed.create()..autodownload = false);

  @override
  State<FeedRow> createState() => _FeedRowState();
}

class _FeedRowState extends State<FeedRow> with ds.Stateful, ds.LoadingState {
  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final placeholder = defaults.isCompact ? SizedBox(width: 0.0, height: 0.0) : SizedBox(width: 24.0, height: 24.0);

    return ds.errors.Boundary(
      ds.CompactingMenu(
        [
          ds.CompactingMenu.expanded(
            Text(
              widget.current.description,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
          ),
          if (widget.current.hasNextCheck())
            ds.CompactingMenu.pinned(ds.Duration.untilISO8601(widget.current.nextCheck)),
          widget.current.autodownload ? Icon(Icons.downloading_rounded) : placeholder,
          widget.current.autoarchive ? Icon(Icons.archive_outlined) : placeholder,
          widget.current.contributing ? Icon(Icons.handshake_outlined) : placeholder,
          storage.SeedIcon(
            widget.current.encryptionSeed,
            classifier: storage.Classifier(
              community: widget.current.encryptionSeed,
            ),
          ),
          ds.LoadingIconButton(
            icon: Icon(Icons.refresh),
            tooltip: "force refresh",
            onPressed: () {
              return httpx
                  .withRetry(() {
                    return context.apirss.refresh(
                      api.FeedCreateRequest(feed: widget.current),
                      options: [context.authz.meta.request],
                    );
                  })
                  .then((resp) {
                    widget.onChange?.call(resp.feed);
                  })
                  .catchError((cause) {
                    setState(() {
                      this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
                    });
                  });
            },
          ),
          ds.LoadingIconButton(
            icon: Icon(Icons.delete_outline),
            tooltip: "delete feed",
            onPressed: () async {
              // the modal sits outside the scope, so resolve the call before opening it.
              final delete = context.apirss.delete;
              ds.modals
                  .of(context)
                  ?.push(
                    ds.Confirmation.yesNo(
                      content: Text(
                        "Are you sure you want to delete the ${widget.current.description} feed?",
                      ),
                      onConfirm: (context) {
                        httpx
                            .withRetry(
                              () => delete(
                                widget.current.id,
                                options: [context.authz.meta.request],
                              ),
                            )
                            .then((resp) => widget.onChange?.call(null))
                            .catchError(
                              (cause) => widget.onChange?.call(null),
                              test: httpx.ErrorsTest.err404,
                            )
                            .catchError((cause) {
                              setState(() {
                                this.cause = ds.errors.cause.unknown(
                                  cause,
                                  onTap: () => this.cause = ds.Cause.zero,
                                );
                              });
                            })
                            .whenComplete(() {
                              ds.modals.of(context)?.push(null);
                            });
                      },
                      onCancel: (context) {
                        ds.modals.of(context)?.push(null);
                      },
                    ),
                  );
            },
          ),
        ],
        icon: Icon(Icons.expand_more_rounded),
      ),
      cause: cause,
      tint: defaults.dangerTint,
      borderRadius: defaults.borderRadius,
    );
  }
}
