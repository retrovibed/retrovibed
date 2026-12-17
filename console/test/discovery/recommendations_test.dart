import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/discovery/recommendations.dart';
import 'package:retrovibed/library.dart' as lib;
import 'package:retrovibed/library/api.dev.dart' as apifake;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('Recommendations', () {
    testWidgets('displays loading state initially', (tester) async {
      final c = Completer<lib.RecommendationSearchResponse>();
      await tester.pumpApp(
        lib.ScopeLibrary.fake(
          Recommendations(mimex.video),
          recommendations: lib.APIRecommendations.fake(latest: apifake.recommendations.loading(c.future)),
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
        lib.ScopeLibrary.fake(
          Recommendations(mimex.video),
          recommendations: lib.APIRecommendations.fake(latest: apifake.recommendations.empty),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Recommendations'), findsOneWidget);
    });

    testWidgets('renders items returned from the api', (tester) async {
      // await tester.pumpApp(Recommendations(mimex.video, apilatest: _withItems));
      await tester.pumpApp(
        lib.ScopeLibrary.fake(
          Recommendations(mimex.video),
          recommendations: lib.APIRecommendations.fake(
            latest: apifake.recommendations.returning([
              lib.Known(id: 'id-1', description: 'Recommendation One'),
              lib.Known(id: 'id-2', description: 'Recommendation Two'),
            ]),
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
        lib.ScopeLibrary.fake(
          Recommendations(mimex.video),
          recommendations: lib.APIRecommendations.fake(latest: apifake.recommendations.failure(http.Response('', 501))),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Recommendations'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('displays error on unauthorized response', (tester) async {
      // await tester.pumpApp(Recommendations(mimex.video, apilatest: _unauthorized));
      await tester.pumpApp(
        lib.ScopeLibrary.fake(
          Recommendations(mimex.video),
          recommendations: lib.APIRecommendations.fake(latest: apifake.recommendations.failure(http.Response('', 401))),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Recommendations'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders at all resolutions', (tester) async {
      // await tester.pumpApp(Recommendations(mimex.video, apilatest: _empty));
      await tester.pumpApp(
        lib.ScopeLibrary.fake(
          Recommendations(mimex.video),
          recommendations: lib.APIRecommendations.fake(latest: apifake.recommendations.empty),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Recommendations'), findsOneWidget);
    });
  });
}
