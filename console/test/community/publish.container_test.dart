import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/community/publish.container.dart';
import 'package:retrovibed/library/api.scope.dart';
import 'package:retrovibed/media/media.pb.dart';
import 'package:retrovibed/media.dart' as apimedia;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _resolutions = Resolutions.variant();

PublishContainer _build({
  VoidCallback? onPublished,
  VoidCallback? onCancel,
}) => PublishContainer(
  onPublished: onPublished ?? () {},
  onCancel: onCancel ?? () {},
);

// a container over a library with the given media, nothing it calls reaches the network.
Widget _library(List<Media> items) => ScopeLibrary.fake(
  apimedia.ScopeMedia.fake(
    _build(),
    media: apimedia.APIMedia.fake(
      search: (req, {host, options = const []}) =>
          Future.value(MediaSearchResponse(next: MediaSearchRequest(), items: items)),
    ),
  ),
);

final _a = Media(id: 'a', description: 'First', mimetype: 'video/mp4');
final _b = Media(id: 'b', description: 'Second', mimetype: 'video/mp4');

void main() {
  group('PublishContainer', () {
    testWidgets('renders step 0 with Library indicator', (tester) async {
      await tester.pumpApp(
        _build(
          onCancel: () {},
          onPublished: () {},
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Library'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('back button absent on step 0', (tester) async {
      await tester.pumpApp(_build());
      await tester.pumpAndSettle();

      expect(find.byIcon(Icons.arrow_back), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('close button calls onCancel', (tester) async {
      bool cancelled = false;

      await tester.pumpApp(_build(onCancel: () => cancelled = true));
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.close));
      await tester.pump();

      expect(cancelled, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('selecting multiple items then continuing advances to step 1', (tester) async {
      await tester.pumpApp(_library([_a, _b]));
      await tester.pumpAndSettle();

      await tester.tap(find.text('First'));
      await tester.pumpAndSettle();
      expect(find.byIcon(Icons.arrow_back), findsNothing, reason: 'selecting does not advance');
      await tester.tap(find.text('Second'));
      await tester.pumpAndSettle();

      await tester.tap(find.text('Continue (2)'));
      await tester.pumpAndSettle();

      expect(find.text('Media Info'), findsOneWidget);
      expect(find.byIcon(Icons.arrow_back), findsOneWidget);
      expect(find.text('First'), findsOneWidget);
      expect(find.text('Second'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('tapping a selected item removes it from the selection', (tester) async {
      await tester.pumpApp(_library([_a, _b]));
      await tester.pumpAndSettle();

      await tester.tap(find.text('First'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Second'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('First'));
      await tester.pumpAndSettle();

      expect(tester.widgetList<Checkbox>(find.byType(Checkbox)).map((c) => c.value), equals([false, true]));
      expect(find.text('Continue (1)'), findsOneWidget);
    });

    testWidgets('edits are kept when going back', (tester) async {
      await tester.pumpApp(_library([_a]));
      await tester.pumpAndSettle();
      await tester.tap(find.text('First'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Continue (1)'));
      await tester.pumpAndSettle();

      await tester.tap(find.text('First'));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).first, 'Edited');
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.arrow_back));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Continue (1)'));
      await tester.pumpAndSettle();

      expect(find.text('Edited'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('removing the last item returns to the library', (tester) async {
      await tester.pumpApp(_library([_a]));
      await tester.pumpAndSettle();
      await tester.tap(find.text('First'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Continue (1)'));
      await tester.pumpAndSettle();

      await tester.tap(find.byTooltip('remove'));
      await tester.pumpAndSettle();

      expect(find.text('Select Content'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders without overflow', (tester) async {
      final entry = _resolutions.currentValue!;

      await tester.pumpApp(
        physicalSize: entry.value,
        _build(),
      );
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    }, variant: _resolutions);
  });
}
