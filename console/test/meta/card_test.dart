import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('meta.Card', () {
    testWidgets('opens the daemon list', (WidgetTester tester) async {
      Widget? opened;
      await tester.pumpApp(meta.Card(onPressed: (w) => opened = w));
      await tester.pumpAndSettle();

      await tester.tap(find.text('Devices'));
      await tester.pumpAndSettle();

      expect(opened, isA<ds.Container>());
      expect((opened as ds.Container).child, isA<meta.DaemonList>());
      expect(tester.takeException(), isNull);
    });
  });
}
