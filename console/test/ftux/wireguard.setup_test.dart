import 'dart:async';
import 'dart:io';

import 'package:desktop_drop/desktop_drop.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/ftux/wireguard.setup.dart';
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/wireguard.dart';
import 'package:retrovibed/wireguard/api.dev.dart' as apifake;

void main() {
  group('WireguardSetup', () {
    final uploading = find.byTooltip('uploading');

    ds.FilesEvent config() {
      final dir = Directory.systemTemp.createTempSync('retrovibed_wireguard_');
      addTearDown(() => dir.deleteSync(recursive: true));
      final file = File('${dir.path}/wg.conf')..writeAsStringSync('[Interface]');
      return ds.FilesEvent(
        files: [DropItemFile(file.path, name: 'wg.conf', mimeType: 'text/plain')],
      );
    }

    bool enabled(WidgetTester tester) =>
        tester
            .widget<OutlinedButton>(find.ancestor(of: find.text('Continue'), matching: find.byType(OutlinedButton)))
            .onPressed !=
        null;

    Future<void> pump(
      WidgetTester tester, {
      required ds.FnFilePicker pick,
      required VoidCallback onDone,
      APIWireguard api = const APIWireguard.fake(),
    }) {
      return tester.pumpApp(
        ds.ScopeFilePicker(
          ScopeWireguard.fake(WireguardSetup(onDone: onDone), wireguard: api),
          pick: pick,
        ),
      );
    }

    // reading the size of the file is real io.
    Future<void> press(WidgetTester tester, {required bool Function() until}) async {
      await tester.tap(find.byType(ds.FileDropWell));
      for (var i = 0; i < 100 && !until(); i++) {
        await tester.runAsync(() => Future.delayed(const Duration(milliseconds: 10)));
        await tester.pump();
      }
      expect(until(), isTrue);
    }

    testWidgets('continue finishes without uploading', (WidgetTester tester) async {
      var done = 0;
      await pump(
        tester,
        pick: ({mimetypes = const [], extensions = const []}) async => const ds.FilesEvent(files: []),
        onDone: () => done++,
      );

      expect(uploading, findsNothing);
      await tester.tap(find.text('Continue'));
      await tester.pumpAndSettle();
      expect(done, 1);
      expect(tester.takeException(), isNull);
    });

    testWidgets('spinner is centered while the file picker is open', (WidgetTester tester) async {
      final pending = Completer<ds.FilesEvent>();
      await pump(
        tester,
        pick: ({mimetypes = const [], extensions = const []}) => pending.future,
        onDone: () {},
      );

      final well = find.byType(ds.FileDropWell);
      final idle = tester.getRect(well);
      await tester.tap(well);
      await tester.pump();

      final spinner = find.byType(CircularProgressIndicator);
      expect(spinner, findsOneWidget);
      expect(tester.getRect(well), idle);
      expect((tester.getCenter(spinner) - idle.center).distance, lessThan(1));
      expect(uploading, findsNothing);
      expect(enabled(tester), isTrue);

      pending.complete(const ds.FilesEvent(files: []));
      await tester.pumpAndSettle();
      expect(spinner, findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('upload shows the transfer icon and disables continue until done', (WidgetTester tester) async {
      final pending = Completer<WireguardUploadResponse>();
      final file = config();
      var uploads = 0;
      var done = 0;
      await pump(
        tester,
        pick: ({mimetypes = const [], extensions = const []}) async => file,
        onDone: () => done++,
        api: APIWireguard.fake(
          upload: (mkreq) {
            uploads++;
            return pending.future;
          },
        ),
      );

      await press(tester, until: () => uploads == 1);
      expect(uploading, findsOneWidget);
      expect(enabled(tester), isFalse);
      expect(done, 0);
      // aligned with continue, at the left edge of the well.
      final icon = tester.getRect(uploading);
      expect(icon.center.dy, moreOrLessEquals(tester.getCenter(find.text('Continue')).dy, epsilon: 1));
      expect(icon.left, moreOrLessEquals(tester.getRect(find.byType(ds.FileDropWell)).left, epsilon: 1));

      // further files are ignored while one is uploading.
      await tester.widget<ds.FileDropWell>(find.byType(ds.FileDropWell)).onDropped(file);
      await tester.runAsync(() => Future.delayed(const Duration(milliseconds: 50)));
      await tester.pump();
      expect(uploads, 1);

      pending.complete(WireguardUploadResponse(wireguard: apifake.data.wireguard()));
      await tester.pumpAndSettle();
      expect(uploading, findsNothing);
      expect(enabled(tester), isTrue);
      expect(done, 1);
      expect(tester.takeException(), isNull);
    });

    testWidgets('failed upload shows the error and enables continue', (WidgetTester tester) async {
      final file = config();
      final error = find.text('an unexpected problem has occurred');
      var done = 0;
      await pump(
        tester,
        pick: ({mimetypes = const [], extensions = const []}) async => file,
        onDone: () => done++,
        api: APIWireguard.fake(upload: (mkreq) => Future.error(http.Response('boom', 500))),
      );

      await press(tester, until: () => error.evaluate().isNotEmpty);
      await tester.pumpAndSettle();
      expect(uploading, findsNothing);
      expect(enabled(tester), isTrue);
      expect(done, 0);
      expect(tester.takeException(), isNull);
    });
  });
}
