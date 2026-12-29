import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/community/publish.content.dart';
import 'package:retrovibed/community/publish.item.dart';
import 'package:retrovibed/media/media.pb.dart';
import 'package:retrovibed/media.dart' as apimedia;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _resolutions = Resolutions.variant();

PublishContent _content({
  List<PublishItem> items = const [],
  void Function(Media)? onToggle,
  VoidCallback? onContinue,
}) => PublishContent(
  items: items,
  onToggle: onToggle ?? (_) {},
  onUploaded: (_) {},
  onContinue: onContinue ?? () {},
);

void main() {
  group('PublishContent', () {
    testWidgets('renders without overflow', (tester) async {
      final entry = _resolutions.currentValue!;

      await tester.pumpApp(
        physicalSize: entry.value,
        SingleChildScrollView(
          child: apimedia.ScopeMedia.fake(
            _content(),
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

    testWidgets('tapping an item toggles it', (tester) async {
      final toggled = <String>[];

      await tester.pumpApp(
        apimedia.ScopeMedia.fake(
          _content(onToggle: (m) => toggled.add(m.id)),
          media: apimedia.APIMedia.fake(
            search: (req, {host, options = const []}) => Future.value(
              MediaSearchResponse(
                next: MediaSearchRequest(),
                items: [Media(id: 'a', description: 'My Video', mimetype: 'video/mp4')],
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('My Video'));
      await tester.pump();
      await tester.tap(find.byType(Checkbox));
      await tester.pump();

      expect(toggled, equals(['a', 'a']));
      expect(tester.takeException(), isNull);
    });

    testWidgets('selected items are checked and counted', (tester) async {
      final selected = Media(id: 'a', description: 'Selected', mimetype: 'video/mp4');
      var continued = false;

      await tester.pumpApp(
        apimedia.ScopeMedia.fake(
          _content(items: [PublishItem(selected)], onContinue: () => continued = true),
          media: apimedia.APIMedia.fake(
            search: (req, {host, options = const []}) => Future.value(
              MediaSearchResponse(
                next: MediaSearchRequest(),
                items: [
                  selected,
                  Media(id: 'b', description: 'Other', mimetype: 'video/mp4'),
                ],
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(tester.widgetList<Checkbox>(find.byType(Checkbox)).map((c) => c.value), equals([true, false]));

      await tester.tap(find.text('Continue (1)'));
      expect(continued, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('cannot continue without a selection', (tester) async {
      var continued = false;

      await tester.pumpApp(apimedia.ScopeMedia.fake(_content(onContinue: () => continued = true)));
      await tester.pumpAndSettle();

      await tester.tap(find.text('Continue'));
      expect(continued, isFalse);
    });

    testWidgets('directories are not offered', (tester) async {
      await tester.pumpApp(
        apimedia.ScopeMedia.fake(
          _content(),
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
