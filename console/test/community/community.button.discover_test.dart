import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/community/api.dart';
import 'package:retrovibed/community/api.scope.dart';
import 'package:retrovibed/community/community.button.discover.dart';
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('DiscoverButton', () {
    late ValueNotifier<DiscoverySearch> search;
    late StreamController<Community> discovered;
    late List<Community> found;
    late List<StreamController<Community>> scans;
    late List<String> queries;
    late int cancelled;

    setUp(() {
      search = ValueNotifier(DiscoverySearch(CommunitySearchRequest()));
      discovered = StreamController<Community>();
      found = [];
      discovered.stream.listen(found.add);
      scans = [];
      queries = [];
      cancelled = 0;
    });

    Future<void> pump(WidgetTester tester, {ds.Storage Function() storage = ds.Storage.memory, bool shown = true}) {
      return tester.pumpApp(
        ds.GatedScope(
          create: storage,
          ScopeCommunity.fake(
            shown ? DiscoverButton(search: search, discovered: discovered.sink) : ds.Empty,
            communities: APICommunities.fake(
              discover: (req, {options = const []}) {
                queries.add(req.query);
                scans.add(StreamController<Community>(onCancel: () => cancelled++));
                return scans.last.stream;
              },
            ),
          ),
        ),
      );
    }

    void scan(String query) => search.value = DiscoverySearch(CommunitySearchRequest(query: query));

    testWidgets('scans for every search and cancels the previous scan', (tester) async {
      await pump(tester);
      await tester.pump();
      expect(queries, isEmpty);

      scan('jazz');
      scan('jazz');
      await tester.pump();
      expect(queries, ['jazz', 'jazz']);
      expect(cancelled, 1);

      scans.last.add(Community(id: '1'));
      await tester.pump();
      expect(found.map((c) => c.id), ['1']);

      await pump(tester, shown: false);
      expect(cancelled, 2);
      expect(discovered.isClosed, isFalse);
      expect(tester.takeException(), isNull);
    });

    testWidgets('pulses while scanning', (tester) async {
      await pump(tester);
      await tester.pump();
      expect(tester.hasRunningAnimations, isFalse);

      scan('jazz');
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400));
      expect(tester.hasRunningAnimations, isTrue);
      final fade = find.descendant(of: find.byType(DiscoverButton), matching: find.byType(FadeTransition));
      expect(tester.widget<FadeTransition>(fade.first).opacity.value, lessThan(1.0));

      scans.last.close();
      await tester.pumpAndSettle();
      expect(tester.hasRunningAnimations, isFalse);
      expect(tester.widget<FadeTransition>(fade.first).opacity.value, 1.0);
      expect(tester.takeException(), isNull);
    });

    for (final (code, reason) in [(402, 'this feature requires an upgraded plan'), (404, 'not found')]) {
      testWidgets('shows why it failed until the next scan: $code', (tester) async {
        await pump(tester);
        await tester.pump();
        scan('jazz');
        scans.last.addError(http.Response('', code));
        await tester.pumpAndSettle();

        final button = find.byType(ds.LoadingIconButton);
        final defaults = ds.Defaults.of(tester.element(button));
        expect(tester.widget<ds.LoadingIconButton>(button).color, defaults.danger);
        await tester.longPress(button);
        await tester.pump(const Duration(seconds: 1));
        expect(find.text(reason), findsOneWidget);
        expect(tester.takeException(), isNull);

        scan('jazz');
        await tester.pump();
        expect(tester.widget<ds.LoadingIconButton>(button).color, isNot(defaults.danger));
        expect(found, isEmpty);
        scans.last.close();
        await tester.pumpAndSettle();
      });
    }

    testWidgets('tapping turns it off and on', (tester) async {
      final storage = ds.Storage.memory();
      await pump(tester, storage: () => storage);
      await tester.pump();
      scan('jazz');
      await tester.pump();

      await tester.tap(find.byType(DiscoverButton));
      await tester.pumpAndSettle();
      expect(cancelled, 1);
      expect(storage.get(DiscoverButton.cacheid), isTrue);
      scan('blues');
      await tester.pumpAndSettle();
      expect(queries, ['jazz']);

      // remembered by a new button.
      await pump(tester, storage: () => storage, shown: false);
      await pump(tester, storage: () => storage);
      scan('rock');
      await tester.pumpAndSettle();
      expect(queries, ['jazz']);

      await tester.tap(find.byType(DiscoverButton));
      await tester.pump();
      expect(queries, ['jazz', 'rock']);
      expect(tester.takeException(), isNull);
    });
  });
}
