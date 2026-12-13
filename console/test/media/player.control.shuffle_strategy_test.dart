import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:media_kit/media_kit.dart';
import 'package:retrovibed/design.kit/modals.dart' as modals;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/media/api.dart' as api;
import 'package:retrovibed/media/play.queue.dart' as playqueue;
import 'package:retrovibed/media/player.control.shuffle.dart';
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

  group('PlayerControlShuffle strategy change', () {
    testWidgets('restarts the playlist from the request of the current media, not the live search state', (
      tester,
    ) async {
      late BuildContext ctx;
      final song = api.Media(id: 'a', description: 'a', mimetype: 'audio/mpeg');
      await tester.pumpApp(
        media.Playlist(
          modals.Node(
            Builder(
              builder: (context) {
                ctx = context;
                return PlayerControlShuffle(media.Playlist.of(context)!.current);
              },
            ),
          ),
        ),
      );
      await _settle(tester);

      final playlist = media.Playlist.of(ctx)!;
      playlist.setPlaylist(
        api.media.request(limit: 10, mimetypes: mimex.of(mimex.icoaudio))..query = 'original',
        song,
        _empty,
      );
      await _settle(tester);

      // the search UX mutates the live search state while the playlist keeps playing.
      playlist.search.value.next.query = 'typed later';

      await tester.tap(find.byType(IconButton));
      await _settle(tester);
      await tester.tap(find.byWidgetPredicate((w) => w is IconButton && w.tooltip == 'Random'));
      await _settle(tester);

      expect(playlist.queue.current.value!.request.query, 'original');
      expect(playlist.search.value.next.query, 'original');
    });
  });
}
