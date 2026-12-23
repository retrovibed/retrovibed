import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/downloads/download.queue.dart';
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _infString = timex.formatISO8601(timex.inf);

media.Download _download({
  required String id,
  required String description,
  required String completedAt,
}) {
  return media.Download(
    completedAt: completedAt,
    initiatedAt: '2025-01-01T00:00:00Z',
    pausedAt: _infString,
    media: media.Media(
      id: id,
      description: description,
      mimetype: 'video/mp4',
      createdAt: '2025-01-01T00:00:00Z',
      archiveId: uuidx.min(),
      torrentId: uuidx.min(),
      knownMediaId: uuidx.min(),
    ),
  );
}

class _FakeWatch {
  final Map<String, StreamController<media.Download>> _controllers = {};

  StreamController<media.Download> operator [](String id) =>
      _controllers.putIfAbsent(id, () => StreamController<media.Download>());

  Future<Stream<media.Download>> call(
    String id, {
    List<httpx.Option> options = const [],
    String Function() endpoint = httpx.host,
  }) async {
    return this[id].stream;
  }
}

void main() {
  group('DownloadQueue', () {
    testWidgets('shows nothing while the pending list is loading', (tester) async {
      final completer = Completer<List<media.Download>>();

      await tester.pumpApp(
        media.ScopeMedia.fake(
          DownloadingScope(DownloadQueue(ValueNotifier(completer.future))),
        ),
      );
      await tester.pump();

      expect(find.text('1 of 1'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('shows the first download and its position once the queue resolves', (tester) async {
      final watch = _FakeWatch();
      final downloads = [
        _download(id: 'a', description: 'First Download', completedAt: _infString),
        _download(id: 'b', description: 'Second Download', completedAt: _infString),
      ];

      await tester.pumpApp(
        media.ScopeMedia.fake(
          // the scope polls and watches through this fake, the queue loads through the inner one.
          DownloadingScope(
            media.ScopeMedia.fake(
              DownloadQueue(ValueNotifier(Future.value(const []))),
              discovered: media.APIDiscovered.fake(
                downloading: (req, {options = const [], endpoint = httpx.host}) async =>
                    media.DownloadSearchResponse(items: downloads),
              ),
            ),
          ),
          discovered: media.APIDiscovered.fake(watch: watch.call),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('First Download'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('shows the active download with the most bytes downloaded, ignoring completed ones', (tester) async {
      final watch = _FakeWatch();
      final downloads = [
        _download(id: 'a', description: 'Least Progress', completedAt: _infString)..downloaded = fixnum.Int64(10),
        _download(id: 'b', description: 'Most Progress', completedAt: _infString)..downloaded = fixnum.Int64(900),
        _download(id: 'c', description: 'Some Progress', completedAt: _infString)..downloaded = fixnum.Int64(500),
        // completed downloads are not active, so they must not win despite having the most bytes.
        _download(id: 'd', description: 'Finished', completedAt: '2025-01-02T00:00:00Z')
          ..downloaded = fixnum.Int64(5000),
      ];

      await tester.pumpApp(
        media.ScopeMedia.fake(
          // the scope polls and watches through this fake, the queue loads through the inner one.
          DownloadingScope(
            media.ScopeMedia.fake(
              DownloadQueue(ValueNotifier(Future.value(const []))),
              discovered: media.APIDiscovered.fake(
                downloading: (req, {options = const [], endpoint = httpx.host}) async =>
                    media.DownloadSearchResponse(items: downloads),
              ),
            ),
          ),
          discovered: media.APIDiscovered.fake(watch: watch.call),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Most Progress'), findsOneWidget);
      expect(find.text('Least Progress'), findsNothing);
      expect(find.text('Some Progress'), findsNothing);
      expect(find.text('Finished'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('does not reopen the watch of a finished download the endpoint still lists', (tester) async {
      final Map<String, int> opened = {};
      final StreamController<media.Download> socket = StreamController<media.Download>.broadcast();
      final media.Download item = _download(id: 'a', description: 'First Download', completedAt: _infString);
      int loads = 0;

      await tester.pumpApp(
        media.ScopeMedia.fake(
          // the scope polls and watches through this fake, the queue loads through the inner one.
          DownloadingScope(
            media.ScopeMedia.fake(
              DownloadQueue(ValueNotifier(Future.value(const []))),
              discovered: media.APIDiscovered.fake(
                downloading: (req, {options = const [], endpoint = httpx.host}) async {
                  loads++;
                  // the database lags the live torrent, so the finished download is still listed.
                  return media.DownloadSearchResponse(items: [item.deepCopy()]);
                },
              ),
            ),
          ),
          discovered: media.APIDiscovered.fake(
            watch: (String id, {List<httpx.Option> options = const [], String Function() endpoint = httpx.host}) async {
              opened[id] = (opened[id] ?? 0) + 1;
              return socket.stream;
            },
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(opened['a'], equals(1));

      socket.add(_download(id: 'a', description: 'First Download', completedAt: '2025-06-01T12:00:00Z'));
      await tester.pump(const Duration(seconds: 1));
      await tester.pump(const Duration(seconds: 1));
      await tester.pump(const Duration(seconds: 30));
      await tester.pumpAndSettle();

      expect(loads, greaterThan(1));
      expect(find.text('First Download'), findsOneWidget);
      expect(opened['a'], equals(1));
      expect(tester.takeException(), isNull);
    });

    testWidgets('advances after the completion hold once a watched in-progress download completes', (tester) async {
      final watch = _FakeWatch();
      final downloads = [
        _download(id: 'a', description: 'First Download', completedAt: _infString),
        _download(id: 'b', description: 'Second Download', completedAt: _infString),
      ];

      await tester.pumpApp(
        media.ScopeMedia.fake(
          // the scope polls and watches through this fake, the queue loads through the inner one.
          DownloadingScope(
            media.ScopeMedia.fake(
              DownloadQueue(
                ValueNotifier(Future.value(const [])),
                minCompletedDisplay: const Duration(milliseconds: 100),
              ),
              discovered: media.APIDiscovered.fake(
                downloading: (req, {options = const [], endpoint = httpx.host}) async =>
                    media.DownloadSearchResponse(items: downloads),
              ),
            ),
          ),
          discovered: media.APIDiscovered.fake(watch: watch.call),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('First Download'), findsOneWidget);

      watch['a'].add(_download(id: 'a', description: 'First Download', completedAt: '2025-06-01T12:00:00Z'));
      // Three separate frame cycles are needed here: one to deliver the stream
      // event and schedule the zero-delay advance timer, one to fire that
      // timer and advance the index, and one for the newly built item's own
      // connect() chain to resolve.
      await tester.pump(const Duration(seconds: 1));
      await tester.pump(const Duration(seconds: 1));
      await tester.pump(const Duration(seconds: 1));

      expect(find.text('Second Download'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('does not treat a download with an unset completedAt as completed', (tester) async {
      final watch = _FakeWatch();
      final downloads = [
        _download(id: 'a', description: 'First Download', completedAt: ''),
        _download(id: 'b', description: 'Second Download', completedAt: _infString),
      ];

      await tester.pumpApp(
        media.ScopeMedia.fake(
          // the scope polls and watches through this fake, the queue loads through the inner one.
          DownloadingScope(
            media.ScopeMedia.fake(
              DownloadQueue(
                ValueNotifier(Future.value(const [])),
                minCompletedDisplay: const Duration(milliseconds: 100),
              ),
              discovered: media.APIDiscovered.fake(
                downloading: (req, {options = const [], endpoint = httpx.host}) async =>
                    media.DownloadSearchResponse(items: downloads),
              ),
            ),
          ),
          discovered: media.APIDiscovered.fake(watch: watch.call),
        ),
      );
      await tester.pump();
      await tester.pump();
      await tester.pump();

      // well past the minimum display: an item wrongly treated as completed
      // would have advanced by now.
      await tester.pump(const Duration(milliseconds: 500));
      await tester.pump();

      expect(find.text('First Download'), findsOneWidget);
      expect(find.text('Second Download'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('reloads active downloads and renders nothing once the last item finishes', (tester) async {
      final watch = _FakeWatch();
      final downloads = [_download(id: 'a', description: 'Only Download', completedAt: _infString)];
      var completed = 0;

      await tester.pumpApp(
        media.ScopeMedia.fake(
          // the scope polls and watches through this fake, the queue loads through the inner one.
          DownloadingScope(
            media.ScopeMedia.fake(
              DownloadQueue(
                ValueNotifier(Future.value(const [])),
                minCompletedDisplay: const Duration(milliseconds: 100),
              ),
              discovered: media.APIDiscovered.fake(
                downloading: (req, {options = const [], endpoint = httpx.host}) async =>
                    media.DownloadSearchResponse(items: completed++ == 0 ? downloads : const []),
              ),
            ),
          ),
          discovered: media.APIDiscovered.fake(watch: watch.call),
        ),
      );
      await tester.pumpAndSettle();
      expect(completed, 1);

      watch['a'].add(_download(id: 'a', description: 'Only Download', completedAt: '2025-06-01T12:00:00Z'));
      await tester.pump(const Duration(seconds: 1));
      await tester.pump(const Duration(seconds: 1));
      await tester.pump(const Duration(seconds: 1));

      expect(completed, 2);
      expect(find.text('Only Download'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('does not reload for an empty active downloads list', (tester) async {
      var completed = 0;

      await tester.pumpApp(
        media.ScopeMedia.fake(
          // the scope polls through this fake, the queue loads through the inner one.
          DownloadingScope(
            media.ScopeMedia.fake(
              DownloadQueue(ValueNotifier(Future.value(const []))),
              discovered: media.APIDiscovered.fake(
                downloading: (req, {options = const [], endpoint = httpx.host}) async {
                  completed++;
                  return media.DownloadSearchResponse();
                },
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(completed, 1);
      expect(tester.takeException(), isNull);
    });

    testWidgets('surfaces an error without throwing when the queue future fails', (tester) async {
      final completer = Completer<List<media.Download>>();

      await tester.pumpApp(
        media.ScopeMedia.fake(
          DownloadingScope(DownloadQueue(ValueNotifier(completer.future))),
        ),
      );
      await tester.pump(); // let AuthzCache settle and mount DownloadQueue before the future errors
      completer.completeError('boom');
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    });
  });
}
