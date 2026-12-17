import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/meta/device.edit.dart';
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

meta.DaemonSearchResponse _response({List<meta.Daemon> items = const []}) {
  return meta.DaemonSearchResponse(items: items, next: meta.DaemonSearchRequest());
}

meta.Daemon _daemon({String id = 'id-1', String description = 'Test Daemon'}) {
  return meta.Daemon(id: id, description: description, hostname: 'host-$id');
}

Future<meta.DaemonSearchResponse> _mockSearchWithItems(meta.DaemonSearchRequest req) {
  return Future.value(
    _response(
      items: [
        _daemon(id: 'id-1', description: 'Alice Server'),
        _daemon(id: 'id-2', description: 'Bob Server'),
      ],
    ),
  );
}

Future<meta.DaemonSearchResponse> _mockSearchEmpty(meta.DaemonSearchRequest req) {
  return Future.value(_response());
}

Future<meta.DaemonSearchResponse> _mockSearchFailure(meta.DaemonSearchRequest req) {
  return Future.error(Exception('search failed'));
}

Finder _downloads() {
  return find.ancestor(of: find.byIcon(Icons.downloading_rounded), matching: find.byType(ds.LoadingIconButton));
}

List<bool> _disabled(WidgetTester tester) {
  return tester.widgetList<ds.LoadingIconButton>(_downloads()).map((b) => b.disabled).toList();
}

// like meta.daemons.download, marks the given record before the request fails.
Future<meta.DaemonUpdateResponse> _downloadFailure(String id, meta.Daemon upd) {
  upd.downloads = true;
  return Future.error(Exception('download failed'));
}

final _resolutions = Resolutions.variant();

void main() {
  group('meta.DaemonList', () {
    testWidgets('renders items once loaded', (WidgetTester tester) async {
      await tester.pumpApp(
        meta.ScopeMeta.fake(meta.DaemonList(), daemons: meta.APIDaemons.fake(search: _mockSearchWithItems)),
      );
      await tester.pumpAndSettle();

      expect(find.text('Alice Server'), findsOneWidget);
      expect(find.text('Bob Server'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders empty state when there are no devices', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        meta.ScopeMeta.fake(meta.DaemonList(), daemons: meta.APIDaemons.fake(search: _mockSearchEmpty)),
      );
      await tester.pumpAndSettle();

      expect(find.text('no other devices found'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('surfaces an error when the search fails', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        meta.ScopeMeta.fake(meta.DaemonList(), daemons: meta.APIDaemons.fake(search: _mockSearchFailure)),
      );
      await tester.pumpAndSettle();

      expect(find.text('an unexpected problem has occurred'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('hides add control in readonly mode', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        meta.ScopeMeta.fake(
          meta.DaemonList(readonly: true),
          daemons: meta.APIDaemons.fake(search: _mockSearchWithItems),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byIcon(Icons.add), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders without overflow', (WidgetTester tester) async {
      final entry = _resolutions.currentValue!;
      await tester.pumpApp(
        physicalSize: entry.value,
        meta.ScopeMeta.fake(meta.DaemonList(), daemons: meta.APIDaemons.fake(search: _mockSearchWithItems)),
      );
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    }, variant: _resolutions);
  });

  group('meta.DaemonList downloads toggle', () {
    testWidgets('moves the downloads target once the server confirms', (WidgetTester tester) async {
      final alice = _daemon(id: 'id-1', description: 'Alice Server')..downloads = true;
      final bob = _daemon(id: 'id-2', description: 'Bob Server');
      await tester.pumpApp(
        meta.ScopeMeta.fake(
          meta.DaemonList(),
          daemons: meta.APIDaemons.fake(
            search: (req) async => _response(items: [alice, bob]),
            download: (id, upd) async => meta.DaemonUpdateResponse(daemon: upd..downloads = true),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(_disabled(tester), [true, false]);

      await tester.tap(find.byIcon(Icons.downloading_rounded).last);
      await tester.pumpAndSettle();

      expect(_disabled(tester), [false, true]);
      expect(tester.takeException(), isNull);
    });

    testWidgets('a failed toggle leaves the listed daemons unchanged', (WidgetTester tester) async {
      final alice = _daemon(id: 'id-1', description: 'Alice Server')..downloads = true;
      final bob = _daemon(id: 'id-2', description: 'Bob Server');
      await tester.pumpApp(
        Scaffold(
          body: meta.ScopeMeta.fake(
            meta.DaemonList(),
            daemons: meta.APIDaemons.fake(
              search: (req) async => _response(items: [alice, bob]),
              download: _downloadFailure,
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.downloading_rounded).last);
      await tester.pumpAndSettle();

      expect(bob.downloads, isFalse);
      expect(_disabled(tester), [true, false]);
    });
  });

  group('meta.DaemonList row errors', () {
    testWidgets('cover the whole row and clear when tapped', (WidgetTester tester) async {
      final bob = _daemon(id: 'id-2', description: 'Bob Server');
      await tester.pumpApp(
        meta.ScopeMeta.fake(
          meta.DaemonList(),
          daemons: meta.APIDaemons.fake(
            search: (req) async => _response(items: [bob]),
            download: _downloadFailure,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.downloading_rounded));
      await tester.pumpAndSettle();

      final row = find.ancestor(of: find.text('Bob Server'), matching: find.byType(ds.ErrorScreen)).at(1);
      final cause = find.descendant(of: row, matching: find.byType(ds.Error));
      expect(cause, findsOneWidget);
      expect(tester.getSize(cause), tester.getSize(row));

      await tester.tap(cause);
      await tester.pumpAndSettle();

      expect(find.descendant(of: row, matching: find.byType(ds.Error)), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });

  group('meta.DaemonList labels', () {
    testWidgets('names the local device instead of its address', (WidgetTester tester) async {
      final local = meta.Daemon(id: 'local', description: httpx.localhost(), hostname: httpx.localhost());
      await tester.pumpApp(
        meta.ScopeMeta.fake(
          meta.DaemonList(),
          daemons: meta.APIDaemons.fake(search: (req) async => _response(items: [local])),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('local library'), findsOneWidget);
      expect(find.text(httpx.localhost()), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });

  group('meta.DaemonList editing', () {
    testWidgets('tapping a row expands its edit form', (WidgetTester tester) async {
      await tester.pumpApp(
        meta.ScopeMeta.fake(meta.DaemonList(), daemons: meta.APIDaemons.fake(search: _mockSearchWithItems)),
      );
      await tester.pumpAndSettle();
      expect(find.byType(DaemonEdit), findsNothing);

      await tester.tap(find.text('Alice Server'));
      await tester.pumpAndSettle();

      expect(find.byType(DaemonEdit), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('readonly rows do not expand', (WidgetTester tester) async {
      await tester.pumpApp(
        meta.ScopeMeta.fake(
          meta.DaemonList(readonly: true),
          daemons: meta.APIDaemons.fake(search: _mockSearchWithItems),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('Alice Server'));
      await tester.pumpAndSettle();

      expect(find.byType(DaemonEdit), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('edits are persisted and applied to the row', (WidgetTester tester) async {
      meta.Daemon? persisted;
      await tester.pumpApp(
        meta.ScopeMeta.fake(
          meta.DaemonList(),
          daemons: meta.APIDaemons.fake(
            search: _mockSearchWithItems,
            update: (id, upd) async {
              persisted = upd.deepCopy();
              return meta.DaemonUpdateResponse(daemon: upd.deepCopy());
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('Alice Server'));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.descendant(of: find.byType(DaemonEdit), matching: find.byType(TextField)).first,
        'Carol Server',
      );
      await tester.pumpAndSettle();

      expect(persisted?.id, 'id-1');
      expect(persisted?.description, 'Carol Server');
      expect(find.text('Alice Server'), findsNothing);
      expect(find.text('Bob Server'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('removal asks for confirmation then drops the row', (WidgetTester tester) async {
      String? removed;
      await tester.pumpApp(
        ds.Node(
          meta.ScopeMeta.fake(
            meta.DaemonList(),
            daemons: meta.APIDaemons.fake(
              search: _mockSearchWithItems,
              delete: (id) async {
                removed = id;
                return meta.DaemonDisableResponse();
              },
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('Alice Server'));
      await tester.pumpAndSettle();
      await tester.tap(find.byIcon(Icons.delete));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 500));
      expect(removed, isNull);

      await tester.tap(find.text('Yes'));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 500));

      expect(removed, 'id-1');
      expect(find.text('Alice Server'), findsNothing);
      expect(find.text('Bob Server'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('the local device can not be removed', (WidgetTester tester) async {
      final local = meta.Daemon(id: 'local', description: httpx.localhost(), hostname: httpx.localhost());
      await tester.pumpApp(
        meta.ScopeMeta.fake(
          meta.DaemonList(),
          daemons: meta.APIDaemons.fake(search: (req) async => _response(items: [local])),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('local library'));
      await tester.pumpAndSettle();

      expect(find.byType(DaemonEdit), findsOneWidget);
      expect(find.byIcon(Icons.delete), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });
}
