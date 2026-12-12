import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:media_kit/media_kit.dart';
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/media/api.dart' as api;
import 'package:retrovibed/media/play.queue.dart' as playqueue;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

// media.Playlist mounts a real media_kit Player, whose native streams keep
// scheduling frames outside the fake-async test clock, so pumpAndSettle()
// never settles here.
Future<void> _settle(WidgetTester tester) async {
  for (var i = 0; i < 10; i++) {
    await tester.pump(const Duration(milliseconds: 50));
  }
}

Stream<playqueue.PlayableMedia> _empty(
  api.MediaSearchRequest req,
  playqueue.PlayQueue queue, {
  List<dynamic> Function()? options,
}) => const Stream.empty();

void main() {
  setUpAll(() {
    MediaKit.ensureInitialized();
  });

  group('Playlist.setPlaylist request', () {
    testWidgets('records the request the playlist was started from on the current media', (tester) async {
      late BuildContext ctx;
      await tester.pumpApp(
        media.Playlist(
          Builder(
            builder: (context) {
              ctx = context;
              return const SizedBox();
            },
          ),
        ),
      );
      await _settle(tester);

      final q = api.media.request(limit: 10, mimetypes: mimex.of(mimex.icomovie))..query = 'lower decks';
      final playlist = media.Playlist.of(ctx)!;
      playlist.setPlaylist(q, api.Media(id: 'a', description: 'a'), _empty);
      await _settle(tester);

      final request = playlist.queue.current.value!.request;
      expect(request.query, 'lower decks');
      expect(request.limit.toInt(), 10);
      expect(mimex.category(request.mimetypes), mimex.video);
    });

    testWidgets('is a copy: later mutation of the search request does not change it', (tester) async {
      late BuildContext ctx;
      await tester.pumpApp(
        media.Playlist(
          Builder(
            builder: (context) {
              ctx = context;
              return const SizedBox();
            },
          ),
        ),
      );
      await _settle(tester);

      final q = api.media.request(limit: 10, mimetypes: mimex.of(mimex.icomovie))..query = 'lower decks';
      final playlist = media.Playlist.of(ctx)!;
      playlist.setPlaylist(q, api.Media(id: 'a', description: 'a'), _empty);
      await _settle(tester);

      // the search UX mutates the live request as the user types / filters.
      q.query = 'something else';
      q.mimetypes
        ..clear()
        ..addAll(mimex.of(mimex.icoaudio));
      playlist.search.value.next.query = 'something else again';

      final request = playlist.queue.current.value!.request;
      expect(request.query, 'lower decks');
      expect(mimex.category(request.mimetypes), mimex.video);
    });

    testWidgets('is replaced when a new playlist is set', (tester) async {
      late BuildContext ctx;
      await tester.pumpApp(
        media.Playlist(
          Builder(
            builder: (context) {
              ctx = context;
              return const SizedBox();
            },
          ),
        ),
      );
      await _settle(tester);

      final playlist = media.Playlist.of(ctx)!;
      playlist.setPlaylist(api.media.request(limit: 10)..query = 'first', api.Media(id: 'a', description: 'a'), _empty);
      await _settle(tester);
      playlist.setPlaylist(
        api.media.request(limit: 10)..query = 'second',
        api.Media(id: 'b', description: 'b'),
        _empty,
      );
      await _settle(tester);

      expect(playlist.queue.current.value!.request.query, 'second');
    });
  });
}
