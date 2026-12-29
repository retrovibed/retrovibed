import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'nettype.icon.dart';
import 'api.dart' as api;
import 'api.scope.dart';
import 'list.row.dart';

class ListDisplay extends StatefulWidget {
  final TextEditingController? controller;
  final FocusNode? focus;
  const ListDisplay({
    super.key,
    this.controller,
    this.focus,
  });

  @override
  State<StatefulWidget> createState() => _ListDisplay();
}

class _ListDisplay extends State<ListDisplay> with ds.Stateful, ds.LoadingState {
  api.WireguardSearchResponse _res = api.wireguard.response(
    next: api.wireguard.request(limit: 32),
  );

  Future<void> refresh(api.WireguardSearchRequest req) {
    return context.apiwireguard
        .get(req)
        .then((v) {
          setState(() {
            _res = v;
            loading = false;
          });

          widget.focus?.requestFocus();
          ds.textediting.refocus(widget.controller);
        })
        .catchError((cause) {
          setState(() {
            loading = false;
          });
        }, test: httpx.ErrorsTest.err404)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unauthorized(cause, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        }, test: httpx.ErrorsTest.unauthorized)
        .catchError((e) {
          setState(() {
            cause = ds.errors.http.auto(e, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        });
  }

  @override
  void initState() {
    super.initState();
    _res.next..query = widget.controller?.text ?? "";
    refresh(_res.next);
  }

  @override
  Widget build(BuildContext context) {
    const mimetypes = [mimex.text.plain];
    final defaults = ds.Defaults.of(context);
    final upload =
        (
          ds.FilesEvent v, {
          StreamSink<httpx.UploadProgress>? progress,
        }) {
          setState(() {
            loading = true;
          });

          final multiparts = v.files.map((c) {
            return api.wireguard.uploadable(c.path, c.name, c.mimeType!);
          });

          return Future.microtask(() {
            return Future.wait(
                  multiparts.map((fv) {
                    return fv.then((v) {
                      return context.apiwireguard
                          .upload((req) {
                            req..files.add(v);
                            return req;
                          })
                          .then(
                            (v) => context.apiwireguard
                                .touch(
                                  v.wireguard.id,
                                  v.wireguard.nettype,
                                  options: [context.authz.meta.request],
                                )
                                .then((_) => v),
                          )
                          .then((uploaded) {
                            setState(() {
                              _res = api.WireguardSearchResponse(
                                items: ds.fnOnChangeOrInsert(
                                  _res.items,
                                  uploaded.wireguard,
                                  (wg) => wg.id == uploaded.wireguard.id,
                                ),
                                next: _res.next,
                              );
                            });
                          })
                          .catchError((c) {
                            setState(() {
                              cause = ds.errors.http.auto(c, onTap: () => this.cause = ds.Cause.zero);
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
      leading: ds.SearchTray(
        controller: widget.controller,
        focus: widget.focus,
        onSubmitted: (v) {
          setState(() {
            _res.next.query = v;
            _res.next.offset = ds.SearchTray.Zero;
          });
          return refresh(_res.next);
        },
        next: (i) {
          setState(() {
            _res.next.offset = i;
          });
          refresh(_res.next);
        },
        current: _res.next.offset,
        empty: _res.items.length < _res.next.limit.toInt(),
        leading: [
          ds.FileDropWell.icon(
            upload,
            mimetypes: mimetypes,
            icon: Icons.add,
          ),
        ],
        autofocus: defaults.desktop,
      ),
      children: _res.items,
      empty: ds.FileDropWell(
        upload,
        margin: defaults.margin,
        mimetypes: mimetypes,
        child: ds.FileDropWell.textual("drop a wireguard configuration file"),
        shape: RoundedRectangleBorder(borderRadius: defaults.borderRadius),
      ),
      ds.Table.expanded<api.Wireguard>((v) {
        final onNettype = (api.WireguardNettype nettype) {
          return api.wireguard
              .touch(
                v.id,
                nettype.value,
                options: [context.authz.meta.request],
              )
              .then((r) {
                final reset = (api.Wireguard v) {
                  if (v.nettype != nettype.value) return v;
                  return v..nettype = api.WireguardNettype.UNSPECIFIED.value;
                };

                final updated = api.WireguardSearchResponse(
                  items: ds.fnOnChange(_res.items.map(reset), r.wireguard, (wg) => wg.id == v.id),
                  next: _res.next,
                );
                setState(() {
                  _res = updated;
                });
              })
              .catchError((cause) {}, test: httpx.ErrorsTest.err404)
              .catchError((c) {
                print("unexpected wireguard failure ${c}");
                setState(() {
                  cause = ds.errors.http.auto(c, onTap: () => this.cause = ds.Cause.zero);
                });
              }, test: httpx.ErrorsTest.httpauto)
              .catchError((c) {
                print("unexpected wireguard failure ${c}");
                setState(() {
                  cause = ds.errors.cause.unknown(c, onTap: () => this.cause = ds.Cause.zero);
                });
              });
        };

        return ListRow(
          v,
          key: ValueKey(v.id),
          onChange: (_, upd) async {
            final updated = api.WireguardSearchResponse(
              items: ds.fnOnChange(_res.items, upd, (wg) => wg.id == upd.id),
              next: _res.next,
            );

            setState(() {
              _res = updated;
            });
          },
          onDelete: (deleted) async {
            final updated = api.WireguardSearchResponse(
              items: ds.fnOnChange(_res.items, null, (wg) => wg.id == deleted.id),
              next: _res.next,
            );
            setState(() {
              _res = updated;
            });
          },
          leading: [
            NettypeIcon(v, key: ValueKey(uuidx.protobuf(v)), onTap: onNettype),
          ],
        );
      }),
    );
  }
}
