import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/design.kit/inputs.dart' as inputs;
import 'package:retrovibed/design.kit/stateful.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/timex.dart' as timex;
import './api.dart' as api;
import './icons.dart' as wgicons;

class Edit extends StatefulWidget {
  final api.Wireguard current;
  final Future<void> Function(api.Wireguard o, api.Wireguard upd) onChange;
  final Future<void> Function(api.Wireguard o) onDelete;

  const Edit(
    this.current, {
    super.key,
    this.onChange = ds.fnAsyncNoopOnChangeV2,
    this.onDelete = ds.fnAsyncNoopOnDelete,
  });

  @override
  State<Edit> createState() => _EditState();
}

class _EditState extends State<Edit> with LoadingState {
  late api.Wireguard _current = widget.current;

  @override
  void initState() {
    super.initState();
    loading = false;
  }

  @override
  void didUpdateWidget(covariant Edit oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (!identical(oldWidget.current, widget.current)) {
      _current = widget.current;
    }
  }

  void _onChange(api.Wireguard updated) {
    setState(() {
      loading = true;
    });

    Future.sync(() => widget.onChange(_current, updated))
        .then((_) {
          _current = updated;
          setState(() => loading = false);
        })
        .catchError((error) {
          setState(() {
            loading = false;
            cause = ds.Errors.httpauto(error, onTap: reseterr);
          });
        }, test: httpx.ErrorsTest.httpauto)
        .catchError((error) {
          setState(() {
            loading = false;
            cause = ds.Error.unknown(error, onTap: reseterr);
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final current = _current;
    return forms.Container(
      cause: cause,
      padding: defaults.padding,
      margin: defaults.margin,
      Column(
        mainAxisSize: MainAxisSize.min,
        spacing: defaults.spacing,
        children: [
          forms.Field(
            label: Text("description"),
            input: TextFormField(
              initialValue: current.description,
              maxLines: 1,
              onChanged: (v) => _onChange(current..description = v),
            ),
            trailing: [
              wgicons.Icons.delete(
                current,
                onPressed: () async {
                  ds.modals.asyncfn(context, (c) {
                    return ds.Confirmation.yesNo(
                      content: Text('Delete ${current.description}?'),
                      onCancel: (_) => c.complete(),
                      onConfirm: (_) {
                        api.wireguard
                            .delete(current.id)
                            .then((_) {
                              widget.onDelete(current).then(c.complete);
                            })
                            .catchError((error) {
                              setState(() {
                                loading = false;
                                cause = ds.Errors.httpauto(error, onTap: reseterr);
                              });
                            }, test: httpx.ErrorsTest.httpauto)
                            .catchError((error) {
                              setState(() {
                                loading = false;
                                cause = ds.Error.unknown(error, onTap: reseterr);
                              });
                            });
                      },
                    );
                  });
                },
              ),
            ],
          ),
          forms.Field(
            label: Text("port"),
            input: TextFormField(
              decoration: InputDecoration(
                helperText: "0 means automatic port detection",
              ),
              initialValue: current.port.toString(),
              keyboardType: TextInputType.number,
              onChanged: (v) {
                final port = int.tryParse(v);
                if (port != null) {
                  _onChange(current..port = port);
                }
              },
            ),
          ),
          forms.Field(
            label: Text("dns rate limit"),
            input: inputs.RateLimit(
              value: current.rateLimitDns,
              presets: const [
                (label: '10/sec', value: 10, unit: 'sec'),
                (label: '100/sec', value: 100, unit: 'sec'),
                (label: '1000/sec', value: 1000, unit: 'sec'),
              ],
              onChanged: (v) {
                _onChange(current..rateLimitDns = v);
              },
            ),
          ),
          forms.Field(
            label: Text("outbound rate limit"),
            input: inputs.RateLimit(
              value: current.rateLimitOutbound,
              presets: const [
                (label: '4/sec', value: 4, unit: 'sec'),
                (label: '10/sec', value: 10, unit: 'sec'),
                (label: '100/sec', value: 100, unit: 'sec'),
              ],
              onChanged: (v) {
                _onChange(current..rateLimitOutbound = v);
              },
            ),
          ),
          forms.Field(
            label: Text("inbound rate limit"),
            input: inputs.RateLimit(
              value: current.rateLimitInbound,
              presets: const [
                (label: '4/sec', value: 4, unit: 'sec'),
                (label: '10/sec', value: 10, unit: 'sec'),
                (label: '100/sec', value: 100, unit: 'sec'),
              ],
              onChanged: (v) {
                _onChange(current..rateLimitInbound = v);
              },
            ),
          ),
          forms.Field(
            label: Text("autoheal expiry"),
            help: ds.Hint(
              Text("how long to wait for a handshake before declaring the tunnel dead, empty uses the default (3m5s)"),
            ),
            input: inputs.Duration(
              // the api carries a time.Duration, nanoseconds.
              value: timex.durations.nanoseconds(current.autohealExpiry),
              onChanged: (v) {
                _onChange(current..autohealExpiry = timex.durations.toNanoseconds(v));
              },
            ),
          ),
          forms.Field(
            label: Text("autoheal max"),
            help: ds.Hint(Text("the cap autoheal backs off to between recoveries, empty uses the default (30m)")),
            input: inputs.Duration(
              value: timex.durations.nanoseconds(current.autohealMax),
              onChanged: (v) {
                _onChange(current..autohealMax = timex.durations.toNanoseconds(v));
              },
            ),
          ),
          forms.Field(
            label: Text("maximum connections"),
            input: inputs.Uint64(
              value: current.maximumConnections,
              presets: [
                (label: '16', value: ds.Int64(16)),
                (label: '32', value: ds.Int64(32)),
                (label: '64', value: ds.Int64(64)),
                (label: 'unlimited', value: ds.Int64(-1)),
              ],
              onChanged: (v) {
                _onChange(current..maximumConnections = v);
              },
            ),
          ),
          forms.Checkbox(
            const Text("dht"),
            value: current.dht,
            onChanged: (v) {
              _onChange(current..dht = v ?? current.dht);
            },
          ),
          const Divider(),
          forms.Presets<api.Wireguard>(
            current: current,
            presets: [
              (label: 'ProtonVPN', apply: (w) => w..rateLimitOutbound = 28),
            ],
            onSelected: _onChange,
          ),
        ],
      ),
    );
  }
}
