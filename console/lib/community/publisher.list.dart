import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import './api.dart' as api;
import './api.scope.dart';
import './publisher.list.row.dart';

// The installed publish plugins. Unlike the search plugin list there is no
// search tray: the catalog endpoint returns every installed module in one
// shot, so paging controls would be inert.
class ListDisplay extends StatefulWidget {
  const ListDisplay({super.key});

  @override
  State<StatefulWidget> createState() => _ListDisplay();
}

class _ListDisplay extends State<ListDisplay> with ds.Stateful, ds.LoadingState {
  api.PluginPublisherSearchResponse _res = api.PluginPublisherSearchResponse();

  Future<void> refresh() {
    setState(() => loading = true);
    return context.apicommunity.publishers
        .search(_res.next, options: [context.authz.meta.request])
        .then((v) {
          setState(() {
            _res = v;
            cause = ds.Cause.zero;
          });
        })
        .catchError((cause) {}, test: httpx.ErrorsTest.err404)
        .catchError((cause) {
          setState(() => this.cause = ds.errors.cause.unauthorized(cause, onTap: () => this.cause = ds.Cause.zero));
        }, test: httpx.ErrorsTest.unauthorized)
        .catchError((cause) {
          setState(() => this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero));
        })
        .whenComplete(() => setState(() => loading = false));
  }

  @override
  void initState() {
    super.initState();
    ds.postframe(refresh);
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final upload =
        (
          ds.FilesEvent v, {
          StreamSink<httpx.UploadProgress>? progress,
        }) {
          setState(() {
            loading = true;
          });

          // .wasm rarely carries a mimetype from the platform's file picker,
          // and the endpoint rejects a blank one.
          final uploads = v.files.map((c) {
            return api.publishers
                .uploadable(c.path, c.name, c.mimeType ?? "application/wasm")
                .then((file) => (file, c.mimeType ?? "application/wasm"));
          });

          return Future.microtask(() {
            return Future.wait(
                  uploads.map((fv) {
                    return fv.then((v) {
                      final (file, mimetype) = v;
                      return context.apicommunity.publishers
                          .upload(
                            file.filename!.replaceAll(RegExp(r'\.wasm$'), ''),
                            mimetype,
                            (req) {
                              req.files.add(file);
                              return req;
                            },
                            options: [context.authz.meta.request],
                          )
                          .then((created) {
                            setState(() {
                              _res.items.add(created.publisher);
                            });
                          })
                          .catchError((cause) {
                            setState(() {
                              this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
                            });
                          });
                    });
                  }),
                )
                .then((v) => ds.NullWidget)
                .catchError((cause) {
                  return ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
                })
                .whenComplete(
                  () => setState(() {
                    loading = false;
                  }),
                );
          });
        };

    return ds.Table(
      loading: loading,
      cause: cause,
      children: _res.items,
      empty: ds.FileDropWell(
        upload,
        extensions: const ['wasm'],
        child: ds.FileDropWell.textual("drop a compiled .wasm publisher"),
        shape: RoundedRectangleBorder(borderRadius: defaults.borderRadius),
      ),
      ds.Table.expanded<api.PluginPublisher>((v) {
        return PublisherRow(
          v,
          key: ValueKey(v.id),
          onDelete: (deleted) {
            setState(() {
              _res.items.removeWhere((p) => p.id == deleted.id);
            });
          },
          // a clone is a plugin in its own right - its own id, its own
          // configuration - so it lands as its own row.
          onClone: (cloned) {
            setState(() {
              _res.items.add(cloned);
            });
          },
          onChange: (updated) {
            setState(() {
              final i = _res.items.indexWhere((p) => p.id == updated.id);
              if (i < 0) return;
              _res.items[i] = updated;
            });
          },
        );
      }),
    );
  }
}
