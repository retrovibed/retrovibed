import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/meta/api.dart' as api;
import 'package:retrovibed/meta/device.edit.dart';
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('DaemonEdit', () {
    testWidgets('reports description and hostname edits', (WidgetTester tester) async {
      api.Daemon? changed;
      await tester.pumpApp(
        DaemonEdit(
          current: api.Daemon(id: 'id-1', description: 'Alice Server', hostname: 'alice:9998'),
          onChange: (v) async {
            changed = v.deepCopy();
            return v;
          },
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Alice Server'), findsOneWidget);
      expect(find.text('alice:9998'), findsOneWidget);

      await tester.enterText(find.byType(TextField).first, 'Carol Server');
      expect(changed?.description, 'Carol Server');

      await tester.enterText(find.byType(TextField).last, 'carol:9998');
      expect(changed?.hostname, 'carol:9998');
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders the deletable control', (WidgetTester tester) async {
      await tester.pumpApp(
        DaemonEdit(
          current: api.Daemon(id: 'id-1', description: 'Alice Server', hostname: 'alice:9998'),
          deletable: const Icon(Icons.delete, key: ValueKey('deletable')),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byKey(const ValueKey('deletable')), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('the local device description is read only', (WidgetTester tester) async {
      await tester.pumpApp(
        DaemonEdit(
          current: api.Daemon(id: 'local', description: httpx.localhost(), hostname: httpx.localhost()),
        ),
      );
      await tester.pumpAndSettle();

      final description = tester.widget<TextField>(find.byType(TextField).first);
      expect(description.controller?.text, 'local library');
      expect(description.readOnly, isTrue);
      expect(description.enabled, isFalse);

      final hostname = tester.widget<TextField>(find.byType(TextField).last);
      expect(hostname.controller?.text, httpx.localhost());
      expect(hostname.enabled, isNot(false));
      expect(tester.takeException(), isNull);
    });
  });
}
