import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'ffi.retro.api.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import './api.dart' as api;
import 'device.edit.dart';
import 'device.manual.dart';
import 'device.typography.dart';

class DaemonList extends StatefulWidget {
  final Future<api.Daemon> Function(api.Daemon v)? onSelect;
  final void Function(api.Daemon d)? onRemove;
  final Future<api.DaemonSearchResponse> Function(api.DaemonSearchRequest) search;
  final Future<api.DaemonUpdateResponse> Function(String id, api.Daemon upd) download;
  final Future<api.DaemonUpdateResponse> Function(String id, api.Daemon upd) update;
  final Future<api.DaemonDisableResponse> Function(String id) delete;
  // excludes daemons that are this device (api.daemons.isLocalDevice) from
  // the rendered rows.
  final bool remoteonly;
  // hides the add/remove/default-downloads-target controls, leaving just the
  // search box and tappable rows.
  final bool readonly;
  final InputDecoration decoration;

  const DaemonList({
    super.key,
    this.search = api.daemons.search,
    this.download = api.daemons.download,
    this.update = api.daemons.update,
    this.delete = api.daemons.delete,
    this.onSelect,
    this.onRemove,
    this.remoteonly = false,
    this.readonly = false,
    this.decoration = const InputDecoration(hintText: "search servers"),
  });

  @override
  State<StatefulWidget> createState() => _DaemonList();
}

class _DaemonList extends State<DaemonList> with ds.LoadingState {
  Widget? _optional = null;
  api.DaemonSearchResponse _res = api.daemons.response();

  Future<void> refresh(api.DaemonSearchRequest req) {
    return widget
        .search(req)
        .then((v) {
          setState(() {
            _res = v;
            loading = false;
          });
        })
        .catchError((e) {
          setState(() {
            cause = ds.Error.unknown(e, onTap: reseterr);
            loading = false;
          });
        });
  }

  @override
  void initState() {
    super.initState();
    refresh(_res.next);
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final current = httpx.host();
    final replace = (api.Daemon v) {
      final replaced = _res.items.map((o) {
        final upd = o.id == v.id
            ? v
            : (o
                ..default_100 = false
                ..downloads = !v.downloads && o.downloads);
        return upd;
      });

      setState(() {
        _res = api.DaemonSearchResponse(items: replaced, next: _res.next);
      });

      return v;
    };

    final items = widget.remoteonly ? _res.items.where((d) => !context.ffiretro.isLocalDevice(d)).toList() : _res.items;

    return ds.Table(
      loading: loading,
      cause: cause,
      children: items,
      decoration: BoxDecoration(
        color: Colors.transparent,
      ),
      empty: ds.Container(Center(child: const Text("no other devices found"))),
      leading: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          ds.SearchTray(
            autofocus: defaults.desktop,
            input: widget.decoration,
            onSubmitted: (v) {
              setState(() {
                _res.next.query = v;
                _res.next.offset = ds.Int64(0);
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
            empty: ds.Int64(_res.items.length) < _res.next.limit,
            leading: [
              if (!widget.readonly)
                IconButton(
                  onPressed: () {
                    setState(() {
                      _optional = _optional != null
                          ? null
                          : ManualConfiguration(
                              (daemon) {
                                setState(() {
                                  _optional = null;
                                  _res.next.offset = ds.Int64(0);
                                });
                                refresh(_res.next);
                              },
                            );
                    });
                  },
                  icon: Icon(_optional == null ? Icons.add : Icons.remove),
                ),
            ],
          ),
          ?_optional,
        ],
      ),
      ds.Table.expanded<api.Daemon>(
        (v) => _RowDisplay(
          key: ValueKey(v.id),
          hostname: current,
          download: widget.download,
          update: widget.update,
          delete: widget.delete,
          current: v,
          readonly: widget.readonly,
          replace: replace,
          onSelect: widget.onSelect == null
              ? null
              : () {
                  return widget.onSelect!(v).then(replace).whenComplete(() {
                    setState(() {});
                  });
                },
          onChange: (upd) {
            setState(() {
              _res = api.DaemonSearchResponse(
                items: ds.fnOnChange(_res.items, upd, (o) => o.id == v.id),
                next: _res.next,
              );
            });
          },
        ),
      ),
    );
  }
}

class _RowDisplay extends StatefulWidget {
  final String hostname;
  final api.Daemon current;
  final bool readonly;
  final Future<api.Daemon> Function()? onSelect;
  final Function(api.Daemon d) replace;
  final Future<api.DaemonUpdateResponse> Function(String id, api.Daemon upd) download;
  final Future<api.DaemonUpdateResponse> Function(String id, api.Daemon upd) update;
  final Future<api.DaemonDisableResponse> Function(String id) delete;
  final void Function(api.Daemon? upd) onChange;
  const _RowDisplay({
    super.key,
    required this.current,
    required this.hostname,
    required this.replace,
    required this.download,
    required this.update,
    required this.delete,
    required this.onChange,
    this.readonly = false,
    this.onSelect,
  });

  @override
  State<_RowDisplay> createState() => _RowDisplayState();
}

class _RowDisplayState extends State<_RowDisplay> with ds.LoadingState {
  Future<void> remove() {
    return ds.modals.asyncfn(
      context,
      ds.Confirmation.dangerous(
        content: Text("Are you sure you want to remove ${widget.current.description}?"),
        onConfirm: (_) => httpx
            .withRetry(() => widget.delete(widget.current.id))
            .then((_) => widget.onChange(null))
            .catchError((_) => widget.onChange(null), test: httpx.ErrorsTest.err404)
            .catchError((cause) {
              setState(() {
                this.cause = ds.Error.unknown(cause, onTap: reseterr);
              });
            }),
      ),
    );
  }

  Future<api.Daemon> update(api.Daemon upd) {
    return httpx
        .withRetry(() => widget.update(upd.id, upd))
        .then((resp) {
          widget.onChange(resp.daemon);
          return resp.daemon;
        })
        .catchError((cause) {
          setState(() {
            this.cause = ds.Error.unknown(cause, onTap: reseterr);
          });
          return upd;
        });
  }

  void select() {
    widget.onSelect!()
        .catchError((cause) {
          setState(() {
            this.cause = ds.Error.offline(cause, onTap: reseterr);
          });
          return widget.current;
        }, test: ds.ErrorTests.offline)
        .catchError((cause) {
          setState(() {
            this.cause = ds.Error.connectivity(cause, onTap: reseterr);
          });
          return widget.current;
        }, test: ds.ErrorTests.connectivity)
        .catchError((cause) {
          setState(() {
            this.cause = ds.Error.unknown(cause, onTap: reseterr);
          });
          return widget.current;
        });
  }

  Future<void> download() {
    return widget
        // send a copy so the listed record only changes once the server confirms.
        .download(widget.current.id, widget.current.deepCopy())
        .then((v) => widget.replace(v.daemon))
        .catchError((cause) {
          setState(() {
            this.cause = ds.Error.unknown(cause, onTap: reseterr);
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final current = widget.current;
    return ds.ErrorScreen(
      cause: cause,
      tint: defaults.dangerTint,
      borderRadius: defaults.borderRadius,
      ds.Container(
        ds.TableRow(
          expanded: widget.readonly
              ? ds.Empty
              : DaemonEdit(
                  current: current,
                  padding: defaults.padding,
                  deletable: context.ffiretro.isLocalDevice(current)
                      ? ds.Empty
                      : ds.LoadingIconButton.delete(
                          color: defaults.danger,
                          tooltip: "remove library",
                          onPressed: remove,
                        ),
                  onChange: update,
                ),
          onTap: widget.onSelect == null ? null : select,
          [
            Opacity(
              opacity: current.hostname == widget.hostname || current.default_100 ? 1.0 : 0.0,
              child: Icon(Icons.check, color: Colors.lightGreenAccent),
            ),
            if (!widget.readonly)
              ds.LoadingIconButton(
                disabled: current.downloads,
                onPressed: download,
                icon: Icon(Icons.downloading_rounded, color: current.downloads ? Colors.lightGreenAccent : null),
                tooltip: current.downloads
                    ? "downloads will be sent to this library by default for background processes"
                    : "mark this library the default for downloads from background processes",
              ),
            Expanded(
              child: Text(
                DaemonTypography.description(current, isLocalDevice: context.ffiretro.isLocalDevice),
                overflow: TextOverflow.ellipsis,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
