import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/community/publish.content.dart';
import 'package:retrovibed/media/media.pb.dart';
import 'package:retrovibed/media.dart' as apimedia;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _resolutions = Resolutions.variant();

void main() {
  group('PublishContent', () {
    testWidgets('renders without overflow', (tester) async {
      final entry = _resolutions.currentValue!;

      await tester.pumpApp(
        physicalSize: entry.value,
        SingleChildScrollView(
          child: apimedia.ScopeMedia.fake(
            PublishContent(onSelect: (_) {}),
            media: apimedia.APIMedia.fake(
              search: (req, {host, options = const []}) => Future.value(
                MediaSearchResponse(
                  next: MediaSearchRequest(),
                  items: [],
                ),
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    }, variant: _resolutions);

    testWidgets('selecting an item calls onSelect with the download', (tester) async {
      Download? received;
      final item = Media(description: 'My Video', mimetype: 'video/mp4');

      await tester.pumpApp(
        apimedia.ScopeMedia.fake(
          PublishContent(onSelect: (d) => received = d),
          media: apimedia.APIMedia.fake(
            search: (req, {host, options = const []}) => Future.value(
              MediaSearchResponse(
                next: MediaSearchRequest(),
                items: [item],
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('My Video'));
      await tester.pump();

      expect(received, isNotNull);
      expect(received!.media.description, equals('My Video'));
    });

    testWidgets('directories are not offered', (tester) async {
      await tester.pumpApp(
        apimedia.ScopeMedia.fake(
          PublishContent(onSelect: (_) {}),
          media: apimedia.APIMedia.fake(
            search: (req, {host, options = const []}) => Future.value(
              MediaSearchResponse(
                next: MediaSearchRequest(),
                items: [
                  Media(description: 'photos', mimetype: mimex.directory),
                  Media(description: 'My Video', mimetype: 'video/mp4'),
                ],
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('photos'), findsNothing);
      expect(find.text('My Video'), findsOneWidget);
    });
  });
}
