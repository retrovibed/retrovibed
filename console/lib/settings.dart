import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/billing.dart' as billing;
import 'package:retrovibed/quotas.dart' as quotas;
import 'package:retrovibed/profiles.dart' as profiles;
import 'package:retrovibed/rss.dart' as rss;
import 'package:retrovibed/wireguard.dart' as wireguard;
import 'package:retrovibed/ddisc/plugin.dart' as ddiscplugin;
import 'package:retrovibed/community/publisher.dart' as publishplugin;
import 'package:retrovibed/google.dart' as google;
import 'package:retrovibed/usermanagement.dart' as usermanagement;
import 'package:retrovibed/debug.dart' as debug;
import 'package:retrovibed/authn.dart' as authn;

class AutoHelp extends StatelessWidget {
  final Widget child;
  const AutoHelp(this.child, {super.key});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return ds.HelpAuto(
      child,
      cacheid: 'settings',
      title: Text("Settings", style: theme.textTheme.titleMedium),
      content: const Text(
        "Configure your account, billing, storage, and integrations. "
        "Manage connected services, RSS feeds, VPN settings, and "
        "user access from this panel.",
      ),
    );
  }
}

class Display extends StatefulWidget {
  final Future<meta.DaemonSearchResponse> Function(meta.DaemonSearchRequest) daemonSearch;
  final Future<Stream<meta.Daemon>> Function({List<httpx.Option> options}) daemonDiscover;

  const Display({
    super.key,
    this.daemonSearch = meta.daemons.search,
    this.daemonDiscover = meta.daemons.discover,
  });

  @override
  State<Display> createState() => _DisplayState();
}

class _DisplayState extends State<Display> {
  Widget _overlay = ds.Empty;
  ValueNotifier<meta.Daemon> _library = ValueNotifier(meta.Daemon());

  final _konamiActivator = ds.SequenceActivator([
    LogicalKeyboardKey.arrowUp,
    LogicalKeyboardKey.arrowUp,
    LogicalKeyboardKey.arrowDown,
    LogicalKeyboardKey.arrowDown,
    LogicalKeyboardKey.arrowLeft,
    LogicalKeyboardKey.arrowRight,
    LogicalKeyboardKey.arrowLeft,
    LogicalKeyboardKey.arrowRight,
    LogicalKeyboardKey.keyB,
    LogicalKeyboardKey.keyA,
  ]);

  void setState(VoidCallback fn) {
    if (!mounted) return;
    super.setState(fn);
  }

  void refresh() {
    setState(() {}); // force rebuild
  }

  @override
  void initState() {
    super.initState();
    _library = meta.EndpointAuto.of(context)?.changed ?? _library;
    _library.addListener(refresh);
  }

  @override
  void dispose() {
    super.dispose();
    _library.removeListener(refresh);
  }

  void overlay(Widget w) {
    setState(() {
      _overlay = w;
    });
  }

  void masked(Widget w) {
    overlay(
      ds.build((context) {
        final defaults = ds.Defaults.of(context);
        return ds.Masked(
          alignment: defaults.isCompact ? Alignment.bottomCenter : Alignment.topCenter,
          reset: () => overlay(ds.Empty),
          borderRadius: defaults.borderRadius,
          w,
        );
      }),
    );
  }

  void full(Widget w) {
    overlay(
      ds.build((context) {
        final defaults = ds.Defaults.of(context);
        final theme = Theme.of(context);
        return ds.Container(
          alignment: defaults.isCompact ? Alignment.bottomCenter : Alignment.topCenter,
          margin: EdgeInsets.zero,
          padding: EdgeInsets.zero,
          clipBehavior: Clip.antiAlias,
          decoration: BoxDecoration(borderRadius: BorderRadius.all(Radius.zero)),
          ds.Container(
            alignment: defaults.isCompact ? Alignment.bottomCenter : Alignment.topCenter,
            margin: defaults.isCompact
                ? EdgeInsets.zero.copyWith(top: defaults.padding.top)
                : EdgeInsets.zero.copyWith(bottom: defaults.padding.bottom),
            decoration: BoxDecoration(
              border: defaults.border,
              borderRadius: defaults.borderRadius,
              color: theme.colorScheme.surface,
            ),
            // ensure the single child scroll view exposes maximum vertical space.
            SizedBox.expand(
              child: LayoutBuilder(
                builder: (context, constraints) {
                  return SingleChildScrollView(
                    child: ConstrainedBox(
                      constraints: constraints,
                      child: w,
                    ),
                  );
                },
              ),
            ),
          ),
        );
      }),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ds.Shortcuts(
      bindings: {
        _konamiActivator: (
          ds.HelpScope.None,
          () {
            masked(debug.DeveloperSettings());
            return KeyEventResult.handled;
          },
        ),
      },
      ds.build((context) {
        final theme = Theme.of(context);
        final defaults = ds.Defaults.of(context);
        final compact = defaults.isCompact;
        final _billing = billing.Registered.of(context);
        final _displaybilling = (_billing.current.subscriptionId.isNotEmpty && context.developer.subscription);
        final margin = defaults.margin / 2;

        return SelectionArea(
          child: ds.Container(
            margin: margin,
            Column(
              verticalDirection: compact ? VerticalDirection.up : VerticalDirection.down,
              spacing: defaults.spacing / 2,
              children: [
                ds.Debug.transparent(
                  meta.DaemonDropdown(
                    library: _library,
                    search: widget.daemonSearch,
                    discover: widget.daemonDiscover,
                    padding: margin,
                    color: theme.colorScheme.surfaceContainerLow,
                    trailing: [
                      Visibility.maintain(
                        visible: _overlay != ds.Empty,
                        child: ds.LoadingIconButton.close(
                          onPressed: () {
                            overlay(ds.Empty);
                            return Future.value(null);
                          },
                        ),
                      ),
                      // _overlay == ds.Empty
                      //     ? ds.Empty
                      //     : ds.LoadingIconButton.close(
                      //         onPressed: () {
                      //           overlay(ds.Empty);
                      //           return Future.value(null);
                      //         },
                      //       ),
                    ],
                  ),
                ),
                Expanded(
                  child: ds.Constrained(
                    ds.Overlay(
                      ds.layout((context, constraints) {
                        const mainAxisExtent = 192.0;
                        const crossAxisExtent = 192.0;
                        int crossAxisCount;

                        if (constraints.maxWidth > mainAxisExtent) {
                          crossAxisCount = constraints.maxWidth ~/ mainAxisExtent;
                        } else {
                          crossAxisCount = 1;
                        }

                        return GridView(
                          reverse: compact,
                          gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
                            crossAxisCount: crossAxisCount,
                            mainAxisExtent: mainAxisExtent,
                            childAspectRatio: crossAxisExtent / mainAxisExtent,
                            crossAxisSpacing: defaults.spacing / 2,
                            mainAxisSpacing: defaults.spacing / 2,
                          ),
                          children: [
                            billing.Card(
                              onPressed: full,
                              margin: EdgeInsets.zero,
                            ),
                            if (_displaybilling) ...[
                              billing.ReferralCard(
                                onPressed: full,
                                margin: EdgeInsets.zero,
                              ),
                              billing.InviteCard(margin: EdgeInsets.zero),
                              quotas.Card(),
                            ],
                            profiles.Card(
                              onPressed: context.developer.debug ? full : null,
                            ),
                            meta.Card(
                              onPressed: full,
                              margin: EdgeInsets.zero,
                            ),
                            rss.Card(
                              onPressed: full,
                              margin: EdgeInsets.zero,
                            ),
                            wireguard.Card(
                              onPressed: full,
                              margin: EdgeInsets.zero,
                            ),
                            ddiscplugin.Card(
                              onPressed: full,
                              margin: EdgeInsets.zero,
                            ),
                            publishplugin.Card(
                              onPressed: full,
                              margin: EdgeInsets.zero,
                            ),
                            usermanagement.Card(
                              onPressed: full,
                              margin: EdgeInsets.zero,
                            ),
                            google.Card(onPressed: full),
                            ds.LongHold(
                              onHold: () {
                                masked(
                                  debug.DeveloperSettings(),
                                );
                              },
                              child: debug.Card(margin: EdgeInsets.zero),
                            ),
                            billing.FounderCard(
                              onPressed: full,
                              margin: EdgeInsets.zero,
                            ),
                            if (context.developer.debug) debug.MeteredCard(onPressed: full, margin: EdgeInsets.zero),
                            if (context.developer.debug)
                              debug.DiagnosticsCard(onPressed: full, margin: EdgeInsets.zero),
                          ],
                        );
                      }),
                      overlay: _overlay,
                    ),
                  ),
                ),
              ],
            ),
          ),
        );
      }),
    );
  }
}
