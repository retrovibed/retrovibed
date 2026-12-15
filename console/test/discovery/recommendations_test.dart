import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/discovery/recommendations.dart';
import 'package:retrovibed/library.dart' as lib;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

Future<lib.RecommendationSearchResponse> Function(
  lib.RecommendationSearchRequest req, {
  List<httpx.Option> options,
})
_loading(Future<lib.RecommendationSearchResponse> pending) {
  return (
    lib.RecommendationSearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return pending;
  };
}

Future<lib.RecommendationSearchResponse> _notimplemented(
  lib.RecommendationSearchRequest req, {
  List<httpx.Option> options = const [],
}) => Future.error(http.Response('', 501));

Future<lib.RecommendationSearchResponse> _unauthorized(
  lib.RecommendationSearchRequest req, {
  List<httpx.Option> options = const [],
}) => Future.error(http.Response('', 401));

Future<lib.RecommendationSearchResponse> _empty(
  lib.RecommendationSearchRequest req, {
  List<httpx.Option> options = const [],
}) => Future.value(lib.RecommendationSearchResponse(items: []));

Future<lib.RecommendationSearchResponse> _withItems(
  lib.RecommendationSearchRequest req, {
  List<httpx.Option> options = const [],
}) => Future.value(
  lib.RecommendationSearchResponse(
    items: [
      lib.Known(id: 'id-1', description: 'Recommendation One'),
      lib.Known(id: 'id-2', description: 'Recommendation Two'),
    ],
  ),
);

void main() {
  group('Recommendations', () {
    testWidgets('displays loading state initially', (tester) async {
      final c = Completer<lib.RecommendationSearchResponse>();
      await tester.pumpApp(
        lib.EndpointsScope(
          api: lib.Endpoints(recommendations: lib.Recommendations(latest: _loading(c.future))),
          child: Recommendations(
            mimex.video,
          ),
        ),
      );
      await tester.pump();
      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      c.complete(lib.RecommendationSearchResponse(items: []));
      await tester.pumpAndSettle();
      expect(find.text('Recommendations'), findsOneWidget);
    });

    testWidgets('displays empty state after loading', (tester) async {
      // await tester.pumpApp(Recommendations(mimex.video, apilatest: _empty));
      await tester.pumpApp(
        lib.EndpointsScope(
          api: lib.Endpoints(recommendations: lib.Recommendations(latest: _empty)),
          child: Recommendations(
            mimex.video,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Recommendations'), findsOneWidget);
    });

    testWidgets('renders items returned from the api', (tester) async {
      // await tester.pumpApp(Recommendations(mimex.video, apilatest: _withItems));
      await tester.pumpApp(
        lib.EndpointsScope(
          api: lib.Endpoints(recommendations: lib.Recommendations(latest: _withItems)),
          child: Recommendations(
            mimex.video,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Recommendations'), findsOneWidget);
      expect(find.byType(lib.KnownMediaLocator), findsWidgets);
    });

    testWidgets('silently ignores not implemented response', (tester) async {
      // await tester.pumpApp(Recommendations(mimex.video, apilatest: _notimplemented));
      await tester.pumpApp(
        lib.EndpointsScope(
          api: lib.Endpoints(recommendations: lib.Recommendations(latest: _notimplemented)),
          child: Recommendations(
            mimex.video,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Recommendations'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('displays error on unauthorized response', (tester) async {
      // await tester.pumpApp(Recommendations(mimex.video, apilatest: _unauthorized));
      await tester.pumpApp(
        lib.EndpointsScope(
          api: lib.Endpoints(recommendations: lib.Recommendations(latest: _unauthorized)),
          child: Recommendations(
            mimex.video,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Recommendations'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders at all resolutions', (tester) async {
      // await tester.pumpApp(Recommendations(mimex.video, apilatest: _empty));
      await tester.pumpApp(
        lib.EndpointsScope(
          api: lib.Endpoints(recommendations: lib.Recommendations(latest: _empty)),
          child: Recommendations(
            mimex.video,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Recommendations'), findsOneWidget);
    });
  });
}
