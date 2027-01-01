import 'package:material_ui/material_ui.dart';
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class APIRecent {
  final apid.FnRecent latest;
  final apid.FnRecentTombstone delete;
  final apid.FnRecentRecord record;
  final apid.FnRecentHistory history;
  const APIRecent({
    this.latest = apid.recent.latest,
    this.delete = apid.recent.delete,
    this.record = apid.recent.record,
    this.history = apid.recent.history,
  });

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIRecent.fake({
    this.latest = apifake.recent.latest,
    this.delete = apifake.recent.delete,
    this.record = apifake.recent.record,
    this.history = apifake.recent.history,
  });
}

class APIKnown {
  final apid.FnKnownSearch search;
  final apid.FnKnownMatch match;
  final apid.FnKnownGet get;
  final apid.FnKnownLatest latest;
  final apid.FnKnownCreate create;
  const APIKnown({
    this.search = apid.known.search,
    this.match = apid.known.match,
    this.get = apid.known.get,
    this.latest = apid.known.latest,
    this.create = apid.known.create,
  });

  const APIKnown.fake({
    this.search = apifake.known.search,
    this.match = apifake.known.match,
    this.get = apifake.known.get,
    this.latest = apifake.known.latest,
    this.create = apifake.known.create,
  });
}

class APIRecommendations {
  final apid.FnRecommendationsSearch latest;
  final apid.FnRecommendationsRequest refresh;
  const APIRecommendations({
    this.latest = apid.recommendations.latest,
    this.refresh = apid.recommendations.refresh,
  });

  const APIRecommendations.fake({
    this.latest = apifake.recommendations.latest,
    this.refresh = apifake.recommendations.refresh,
  });
}

class EndpointsLibrary {
  final APIRecent recent;
  final APIKnown known;
  final APIRecommendations recommendations;

  const EndpointsLibrary({
    this.recent = const APIRecent(),
    this.known = const APIKnown(),
    this.recommendations = const APIRecommendations(),
  });
}

class ScopeLibrary extends InheritedWidget {
  static final ScopeLibrary real = ScopeLibrary(api: EndpointsLibrary(), child: const SizedBox());
  final EndpointsLibrary api;

  const ScopeLibrary({required this.api, required super.child, super.key});

  // every group is faked unless overridden:
  //   ScopeLibrary.fake(Recent(v), recent: APIRecent.fake(latest: apifake.recent.empty))
  factory ScopeLibrary.fake(
    Widget child, {
    Key? key,
    APIRecent recent = const APIRecent.fake(),
    APIKnown known = const APIKnown.fake(),
    APIRecommendations recommendations = const APIRecommendations.fake(),
  }) {
    return ScopeLibrary(
      key: key,
      child: child,
      api: EndpointsLibrary(recent: recent, known: known, recommendations: recommendations),
    );
  }

  @override
  bool updateShouldNotify(ScopeLibrary old) => false;
}

extension APILibraryContext on BuildContext {
  EndpointsLibrary get apilibrary => getInheritedWidgetOfExactType<ScopeLibrary>()?.api ?? ScopeLibrary.real.api;
}
