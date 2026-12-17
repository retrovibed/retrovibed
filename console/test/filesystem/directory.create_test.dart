import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/filesystem.dart' as filesystem;
import 'package:retrovibed/filesystem/directory.create.dart';
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('DirectoryCreate', () {
    testWidgets('renders without overflow', (WidgetTester tester) async {
      await tester.pumpApp(
        filesystem.ScopeFilesystem.fake(
          DirectoryCreate(
            parent: 'parent-id',
            onCreated: (_) {},
            onCancel: () {},
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    });

    testWidgets('submitting a name calls create and onCreated with the resulting media', (
      WidgetTester tester,
    ) async {
      media.Media? created;

      await tester.pumpApp(
        filesystem.ScopeFilesystem.fake(
          DirectoryCreate(
            parent: 'parent-id',
            onCreated: (m) => created = m,
            onCancel: () {},
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'New Folder');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(created, isNotNull);
      expect(created?.description, 'New Folder');
      expect(tester.takeException(), isNull);
    });

    testWidgets('submitting an empty name does nothing', (
      WidgetTester tester,
    ) async {
      var created = false;

      await tester.pumpApp(
        filesystem.ScopeFilesystem.fake(
          DirectoryCreate(
            parent: 'parent-id',
            onCreated: (_) => created = true,
            onCancel: () {},
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.check));
      await tester.pumpAndSettle();

      expect(created, isFalse);
      expect(tester.takeException(), isNull);
    });

    testWidgets('a failed create surfaces an error', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        filesystem.ScopeFilesystem.fake(
          DirectoryCreate(
            parent: 'parent-id',
            onCreated: (_) {},
            onCancel: () {},
          ),
          filesystem: filesystem.APIFilesystem.fake(
            create: (req, {options = const []}) => Future.error(Exception('create failed')),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'New Folder');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(find.text('an unexpected problem has occurred'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('tapping the close icon calls onCancel', (
      WidgetTester tester,
    ) async {
      var cancelled = false;

      await tester.pumpApp(
        filesystem.ScopeFilesystem.fake(
          DirectoryCreate(
            parent: 'parent-id',
            onCreated: (_) {},
            onCancel: () => cancelled = true,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.close));
      await tester.pumpAndSettle();

      expect(cancelled, isTrue);
      expect(tester.takeException(), isNull);
    });
  });
}
