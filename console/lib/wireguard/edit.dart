import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/design.kit/inputs.dart' as inputs;
import 'package:retrovibed/design.kit/stateful.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/timex.dart' as timex;
import './api.dart' as api;
import './api.scope.dart';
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
  State<Edit> createState() => _EditState(current: current);
}

class _EditState extends State<Edit> with Stateful, LoadingState {
  api.Wireguard _current;

  _EditState({
    required api.Wireguard current,
  }) : _current = current;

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

  bool _endpoint(String v) {
    final uri = Uri.tryParse(v.trim());
    return v.trim().isEmpty || (uri != null && uri.isScheme('https') && uri.host.isNotEmpty);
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
            cause = ds.errors.http.auto(error, onTap: () => this.cause = ds.Cause.zero);
          });
        }, test: httpx.ErrorsTest.httpauto)
        .catchError((error) {
          setState(() {
            loading = false;
            cause = ds.errors.cause.unknown(error, onTap: () => this.cause = ds.Cause.zero);
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final current = _current;
    return forms.Container(
      cause: cause,
      margin: defaults.margin,
      Column(
        mainAxisSize: MainAxisSize.min,
        spacing: defaults.spacing,
        children: [
          forms.Field(
            padding: defaults.padding,
            label: Text("description"),
            help: ds.Hint(Text("a name to identify this tunnel")),
            input: TextFormField(
              initialValue: current.description,
              maxLines: 1,
              onChanged: (v) => _onChange(current..description = v),
            ),
            trailing: [
              forms.presets.Dropdown<api.Wireguard>(
                current: current,
                tooltip: "presets",
                help: ds.Hint(
                  Text("apply recommended settings for providers, custom means the values match no preset"),
                ),
                presets: [
                  (label: 'Proton', apply: (w) => w..rateLimitOutbound = 28),
                ],
                onSelected: _onChange,
              ),
              wgicons.Icons.delete(
                current,
                color: defaults.danger,
                tooltip: "delete tunnel",
                onPressed: () {
                  // the modal sits outside the scope, so resolve the call before opening it.
                  final delete = context.apiwireguard.delete;
                  return ds.modals
                      .asyncfn(
                        context,
                        ds.Confirmation.dangerous(
                          content: Text('Delete ${current.description}?'),
                          onConfirm: (_) => httpx
                              .withRetry(() => delete(current.id))
                              .then((_) => widget.onDelete(current))
                              .catchError((_) => widget.onDelete(current), test: httpx.ErrorsTest.err404),
                        ),
                      )
                      .catchError((error) {
                        setState(() {
                          loading = false;
                          cause = ds.errors.http.auto(error, onTap: () => this.cause = ds.Cause.zero);
                        });
                      }, test: httpx.ErrorsTest.httpauto)
                      .catchError((error) {
                        setState(() {
                          loading = false;
                          cause = ds.errors.cause.unknown(error, onTap: () => this.cause = ds.Cause.zero);
                        });
                      });
                },
              ),
            ],
          ),
          forms.Field(
            padding: defaults.padding,
            label: Text("port"),
            help: ds.Hint(Text("the local UDP port the tunnel listens on, 0 means automatic port detection")),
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
            padding: defaults.padding,
            label: Text("dns over https"),
            help: ds.Hint(
              Text("the endpoint used to resolve hostnames inside the tunnel, empty uses the dns servers of the vpn"),
            ),
            input: TextFormField(
              decoration: const InputDecoration(
                hintText: "https://1.1.1.1/dns-query",
                helperText: "empty uses the dns servers of the vpn",
              ),
              initialValue: current.dnsOverHttps,
              keyboardType: TextInputType.url,
              autovalidateMode: AutovalidateMode.onUserInteraction,
              validator: (v) => _endpoint(v ?? '') ? null : "must be a https url",
              onChanged: (v) {
                if (!_endpoint(v)) return;
                _onChange(current..dnsOverHttps = v.trim());
              },
            ),
          ),
          forms.Field(
            padding: defaults.padding,
            label: Text("dns rate limit"),
            help: ds.Hint(Text("the maximum number of dns lookups per second made through the tunnel")),
            input: inputs.RateLimit(
              value: current.rateLimitDns,
              presets: const [
                (label: '10 / sec', value: 10, unit: 'sec'),
                (label: '100 / sec', value: 100, unit: 'sec'),
                (label: '1000 / sec', value: 1000, unit: 'sec'),
              ],
              onChanged: (v) {
                _onChange(current..rateLimitDns = v);
              },
            ),
          ),
          forms.Field(
            padding: defaults.padding,
            label: Text("outbound rate limit"),
            help: ds.Hint(Text("the maximum number of new outbound connections per second through the tunnel")),
            input: inputs.RateLimit(
              value: current.rateLimitOutbound,
              presets: const [
                (label: '4 / sec', value: 4, unit: 'sec'),
                (label: '8 / sec', value: 8, unit: 'sec'),
                (label: '32 / sec', value: 32, unit: 'sec'),
                (label: '64 / sec', value: 64, unit: 'sec'),
              ],
              onChanged: (v) {
                _onChange(current..rateLimitOutbound = v);
              },
            ),
          ),
          forms.Field(
            padding: defaults.padding,
            label: Text("inbound rate limit"),
            help: ds.Hint(Text("the maximum number of new inbound connections per second accepted through the tunnel")),
            input: inputs.RateLimit(
              value: current.rateLimitInbound,
              presets: const [
                (label: '4 / sec', value: 4, unit: 'sec'),
                (label: '8 / sec', value: 8, unit: 'sec'),
                (label: '32 / sec', value: 32, unit: 'sec'),
                (label: '64 / sec', value: 64, unit: 'sec'),
              ],
              onChanged: (v) {
                _onChange(current..rateLimitInbound = v);
              },
            ),
          ),
          forms.Field(
            padding: defaults.padding,
            label: Text("autoheal expiry"),
            help: ds.Hint(
              Text("how long to wait for a handshake before declaring the tunnel dead, empty uses the default (3m5s)"),
            ),
            input: inputs.Duration(
              tooltip: "how long to wait for a handshake before declaring the tunnel dead",
              // the api carries a time.Duration, nanoseconds.
              value: timex.durations.nanoseconds(current.autohealExpiry),
              onChanged: (v) {
                _onChange(current..autohealExpiry = timex.durations.toNanoseconds(v));
              },
            ),
          ),
          forms.Field(
            padding: defaults.padding,
            label: Text("autoheal max"),
            help: ds.Hint(Text("the cap autoheal backs off to between recoveries, empty uses the default (30m)")),
            input: inputs.Duration(
              tooltip: "the cap autoheal backs off to between recoveries",
              value: timex.durations.nanoseconds(current.autohealMax),
              onChanged: (v) {
                _onChange(current..autohealMax = timex.durations.toNanoseconds(v));
              },
            ),
          ),
          forms.Field(
            padding: defaults.padding,
            label: Text("maximum connections"),
            help: ds.Hint(
              Text(
                "the maximum number of concurrent connections allowed through the tunnel, unlimited removes the cap",
              ),
            ),
            input: inputs.Uint64(
              tooltip: "the maximum number of concurrent connections allowed through the tunnel",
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
            tooltip: "allow dht peer discovery through the tunnel",
            help: ds.Hint(Text("allow dht (distributed hash table) peer discovery through the tunnel")),
            value: current.dht,
            onChanged: (v) {
              _onChange(current..dht = v ?? current.dht);
            },
          ),
        ],
      ),
    );
  }
}
