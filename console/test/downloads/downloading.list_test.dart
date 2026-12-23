import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/downloads/downloading.list.dart';
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

Future<media.DownloadSearchResponse> _mockSearchEmpty(
  media.DownloadSearchRequest req, {
  List<httpx.Option> options = const [],
  String Function() endpoint = httpx.host,
}) async {
  return media.discoveredsearch.response(
    next: media.discoveredsearch.request(limit: 32),
  );
}

final _resolutions = Resolutions.variant();

void main() {
  group('DownloadingListDisplay', () {
    testWidgets('takes up zero height when empty', (WidgetTester tester) async {
      await tester.pumpApp(
        MediaQuery(
          data: const MediaQueryData(
            padding: EdgeInsets.only(top: 24, bottom: 34),
          ),
          child: media.ScopeMedia.fake(
            DownloadingListDisplay(StreamController<media.Download>.broadcast()),
            discovered: media.APIDiscovered.fake(downloading: _mockSearchEmpty),
          ),
        ),
      );
      await tester.pumpAndSettle();
      final size = tester.getSize(find.byType(DownloadingListDisplay));
      expect(size.height, equals(0.0));
    });

    testWidgets('refreshes the list when a watched download completes', (WidgetTester tester) async {
      final StreamController<media.Download> stream = StreamController<media.Download>();
      final media.Download inprogress = media.Download(
        completedAt: timex.formatISO8601(timex.inf),
        media: media.Media(
          id: 'a',
          description: 'First Download',
          mimetype: 'video/mp4',
          createdAt: '2025-01-01T00:00:00Z',
          archiveId: uuidx.min(),
          torrentId: uuidx.min(),
          knownMediaId: uuidx.min(),
        ),
      );
      int searches = 0;

      await tester.pumpApp(
        media.ScopeMedia.fake(
          // the scope watches through this fake, the list loads through the inner one.
          DownloadingScope(
            media.ScopeMedia.fake(
              DownloadingListDisplay(StreamController<media.Download>.broadcast()),
              discovered: media.APIDiscovered.fake(
                downloading:
                    (
                      media.DownloadSearchRequest req, {
                      List<httpx.Option> options = const [],
                      String Function() endpoint = httpx.host,
                    }) async {
                      searches++;
                      return media.discoveredsearch.response(next: req)..items.add(inprogress);
                    },
              ),
            ),
          ),
          discovered: media.APIDiscovered.fake(
            downloading: _mockSearchEmpty,
            watch:
                (String id, {List<httpx.Option> options = const [], String Function() endpoint = httpx.host}) async =>
                    stream.stream,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(searches, equals(1));

      stream.add(inprogress.deepCopy()..completedAt = '2025-06-01T12:00:00Z');
      await tester.pumpAndSettle();

      expect(searches, equals(2));
      expect(tester.takeException(), isNull);
    });

    testWidgets('does not reopen the watch of remaining rows when one of several downloads completes', (
      WidgetTester tester,
    ) async {
      media.Download mk(String id) => media.Download(
        completedAt: timex.formatISO8601(timex.inf),
        media: media.Media(
          id: id,
          description: 'Download $id',
          mimetype: 'video/mp4',
          createdAt: '2025-01-01T00:00:00Z',
          archiveId: uuidx.min(),
          torrentId: uuidx.min(),
          knownMediaId: uuidx.min(),
        ),
      );
      final Map<String, StreamController<media.Download>> sockets = {};
      final Map<String, int> opened = {};
      final Map<String, int> closed = {};
      final List<media.Download> items = [mk('a'), mk('b'), mk('c')];

      await tester.pumpApp(
        media.ScopeMedia.fake(
          // the scope watches through this fake, the list loads through the inner one.
          DownloadingScope(
            media.ScopeMedia.fake(
              DownloadingListDisplay(StreamController<media.Download>.broadcast()),
              discovered: media.APIDiscovered.fake(
                downloading:
                    (
                      media.DownloadSearchRequest req, {
                      List<httpx.Option> options = const [],
                      String Function() endpoint = httpx.host,
                    }) async {
                      return media.discoveredsearch.response(next: req)..items.addAll(items);
                    },
              ),
            ),
          ),
          discovered: media.APIDiscovered.fake(
            downloading: _mockSearchEmpty,
            watch: (String id, {List<httpx.Option> options = const [], String Function() endpoint = httpx.host}) async {
              opened[id] = (opened[id] ?? 0) + 1;
              final StreamController<media.Download> c = StreamController<media.Download>(
                onCancel: () => closed[id] = (closed[id] ?? 0) + 1,
              );
              sockets[id] = c;
              return c.stream;
            },
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(opened, equals({'a': 1, 'b': 1, 'c': 1}));

      // 'a' completes; the server no longer lists it so the remaining rows shift position.
      items.removeAt(0);
      sockets['a']!.add(mk('a')..completedAt = '2025-06-01T12:00:00Z');
      await tester.pumpAndSettle();

      // the periodic refresh must not tear down the watches of rows that are still shown.
      await tester.pump(const Duration(seconds: 21));
      await tester.pumpAndSettle();

      expect(opened['b'], equals(1));
      expect(opened['c'], equals(1));
      expect(closed['b'], isNull);
      expect(closed['c'], isNull);
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders without overflow', (WidgetTester tester) async {
      final entry = _resolutions.currentValue!;
      await tester.pumpApp(
        media.ScopeMedia.fake(
          DownloadingListDisplay(StreamController<media.Download>.broadcast()),
          discovered: media.APIDiscovered.fake(downloading: _mockSearchEmpty),
        ),
        physicalSize: entry.value,
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
    }, variant: _resolutions);
  });
}
