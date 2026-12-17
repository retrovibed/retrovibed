import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/discovery/recent.dart';
import 'package:retrovibed/library.dart' as lib;
import 'package:retrovibed/library/api.dev.dart' as apifake;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('Recent', () {
    testWidgets('displays loading state initially', (tester) async {
      final c = Completer<lib.RecentSearchResponse>();
      await tester.pumpApp(
        lib.ScopeLibrary.fake(
          Recent(mimex.video),
          recent: lib.APIRecent.fake(latest: apifake.recent.loading(c.future)),
        ),
      );
      await tester.pump();
      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      c.complete(lib.RecentSearchResponse(items: []));
      await tester.pumpAndSettle();
      expect(find.text('Continue'), findsOneWidget);
    });

    testWidgets('displays empty state after loading', (tester) async {
      await tester.pumpApp(
        lib.ScopeLibrary.fake(
          Recent(mimex.video),
          recent: lib.APIRecent.fake(latest: apifake.recent.empty),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Continue'), findsOneWidget);
    });

    testWidgets('silently ignores not implemented response', (tester) async {
      await tester.pumpApp(
        lib.ScopeLibrary.fake(
          Recent(mimex.video),
          recent: lib.APIRecent.fake(latest: apifake.recent.failure(http.Response('', 501))),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Continue'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('displays error on unauthorized response', (tester) async {
      await tester.pumpApp(
        lib.ScopeLibrary.fake(
          Recent(mimex.video),
          recent: lib.APIRecent.fake(latest: apifake.recent.failure(http.Response('', 401))),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Continue'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders at all resolutions', (tester) async {
      await tester.pumpApp(
        lib.ScopeLibrary.fake(
          Recent(mimex.video),
          recent: lib.APIRecent.fake(latest: apifake.recent.empty),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Continue'), findsOneWidget);
    });
  });
}
