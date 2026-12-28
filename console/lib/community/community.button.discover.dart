import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'api.dart';
import 'api.scope.dart';

// DiscoverySearch is compared by identity, like media.MediaSearchState: a refresh with the same request scans again.
class DiscoverySearch {
  final CommunitySearchRequest next;
  DiscoverySearch(this.next);
}

// DiscoverButton looks for communities matching the search and shows whether it's still looking.
// tapping it turns discovery on/off, the choice is remembered.
class DiscoverButton extends StatefulWidget {
  static const cacheid = 'community.discovery.disabled';

  final ValueNotifier<DiscoverySearch> search;
  // owned by the caller, failures are shown by the button instead.
  final StreamSink<Community> discovered;

  const DiscoverButton({super.key, required this.search, required this.discovered});

  @override
  State<DiscoverButton> createState() => _DiscoverButtonState();
}

class _DiscoverButtonState extends State<DiscoverButton> with SingleTickerProviderStateMixin, ds.Stateful {
  late final AnimationController _pulse = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 800),
    lowerBound: 0.2,
    value: 1.0,
  );
  StreamSubscription<Community> _scanning = const Stream<Community>.empty().listen(null);
  StreamSubscription<bool> _toggled = const Stream<bool>.empty().listen(null);

  @override
  void initState() {
    super.initState();
    _toggled = context.gated.watch(DiscoverButton.cacheid).listen((_) => _scan());
    widget.search.addListener(_scan);
  }

  @override
  void dispose() {
    widget.search.removeListener(_scan);
    _toggled.cancel();
    _scanning.cancel();
    _pulse.dispose();
    super.dispose();
  }

  void _scan() {
    _scanning.cancel();
    _idle(ds.Cause.zero);
    if (context.gated.get(DiscoverButton.cacheid)) return;

    _pulse.repeat(reverse: true);
    _scanning = context.apicommunity.communities
        .discover(widget.search.value.next, options: [context.authz.meta.request])
        .listen(
          widget.discovered.add,
          onError: (cause) => _idle(ds.errors.http.auto(cause)),
          onDone: () => _idle(ds.Cause.zero),
          cancelOnError: true,
        );
  }

  void _idle(ds.Cause cause) {
    _pulse.value = 1.0;
    this.cause = cause;
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final theme = Theme.of(context);
    final disabled = context.gated.get(DiscoverButton.cacheid);
    final failed = cause != ds.Cause.zero;
    final status = switch ((disabled, _pulse.isAnimating, failed)) {
      (true, _, _) => const Text("discovery is off"),
      (_, true, _) => const Text("looking for communities"),
      (_, _, true) => (cause as ds.Cause).child,
      _ => const Text("discovery is on"),
    };

    return Tooltip(
      richMessage: WidgetSpan(child: status),
      decoration: BoxDecoration(
        color: theme.colorScheme.surface,
        border: defaults.border,
        borderRadius: defaults.borderRadius,
      ),
      child: FadeTransition(
        opacity: _pulse,
        child: ds.LoadingIconButton(
          icon: const Icon(Icons.travel_explore_rounded),
          color: disabled
              ? theme.disabledColor
              : failed
              ? defaults.danger
              : theme.colorScheme.primary,
          onPressed: () async => context.gated.set(DiscoverButton.cacheid, !disabled),
          help: ds.Hint(const Text("look for new communities when searching, tap to turn it on or off")),
        ),
      ),
    );
  }
}
