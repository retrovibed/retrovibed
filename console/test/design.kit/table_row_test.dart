import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('TableRow autoexpand', () {
    testWidgets('autoexpand: false starts collapsed', (tester) async {
      await tester.pumpApp(
        ds.TableRow.single(
          Text('row'),
          expanded: Text('panel'),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('panel'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('autoexpand: false shows panel after one tap', (tester) async {
      await tester.pumpApp(
        ds.TableRow.single(
          Text('row'),
          expanded: Text('panel'),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(InkWell));
      await tester.pumpAndSettle();

      expect(find.text('panel'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('autoexpand: true starts expanded with no tap', (tester) async {
      await tester.pumpApp(
        ds.TableRow.single(
          Text('row'),
          expanded: Text('panel'),
          autoexpand: true,
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('panel'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('autoexpand: true still toggles closed on tap', (tester) async {
      await tester.pumpApp(
        ds.TableRow.single(
          Text('row'),
          expanded: Text('panel'),
          autoexpand: true,
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('panel'), findsOneWidget);

      await tester.tap(find.byType(InkWell));
      await tester.pumpAndSettle();

      expect(find.text('panel'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('autoexpand: true with no expandable panel uses onTap', (tester) async {
      int taps = 0;

      await tester.pumpApp(
        ds.TableRow.single(
          Text('row'),
          autoexpand: true,
          onTap: () => taps++,
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(InkWell));
      await tester.pumpAndSettle();

      expect(taps, 1);
      expect(tester.takeException(), isNull);
    });
  });

  group('TableRow onTap failure', () {
    testWidgets('a ds.Error failure is displayed on the row', (tester) async {
      await tester.pumpApp(
        ds.TableRow.single(
          Text('row'),
          onTap: () => Future.error(ds.errors.cause.text('boom')),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('boom'), findsNothing);

      await tester.tap(find.byType(InkWell).first);
      await tester.pumpAndSettle();

      expect(find.text('boom'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('any other failure is displayed as ds.Error.unknown', (tester) async {
      await tester.pumpApp(
        ds.TableRow.single(
          Text('row'),
          onTap: () => Future.error(Exception('plain')),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(InkWell).first);
      await tester.pumpAndSettle();

      expect(find.text('an unexpected problem has occurred'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });

  group('TableRow onTap precedence', () {
    testWidgets('onTap wins over expand toggle', (tester) async {
      int taps = 0;

      await tester.pumpApp(
        ds.TableRow.single(
          Text('row'),
          expanded: Text('panel'),
          onTap: () => taps++,
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(InkWell));
      await tester.pumpAndSettle();

      expect(taps, 1);
      expect(find.text('panel'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('onTap does not collapse an autoexpanded panel', (tester) async {
      int taps = 0;

      await tester.pumpApp(
        ds.TableRow.single(
          Text('row'),
          expanded: Text('panel'),
          autoexpand: true,
          onTap: () => taps++,
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(InkWell));
      await tester.pumpAndSettle();

      expect(taps, 1);
      expect(find.text('panel'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('no onTap and no expanded panel is not tappable', (tester) async {
      await tester.pumpApp(
        ds.TableRow.single(
          Text('row'),
        ),
      );
      await tester.pumpAndSettle();

      final inkwell = tester.widget<InkWell>(find.byType(InkWell));
      expect(inkwell.onTap, isNull);
      expect(inkwell.mouseCursor, isNull);
      expect(tester.takeException(), isNull);
    });

    testWidgets('parent controlled expansion via onTap', (tester) async {
      bool focused = false;

      await tester.pumpApp(
        StatefulBuilder(
          builder: (context, setState) => ds.TableRow.single(
            Text('row'),
            autoexpand: true,
            onTap: () => setState(() => focused = !focused),
            expanded: focused ? Text('panel') : ds.Empty,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('panel'), findsNothing);

      await tester.tap(find.byType(InkWell));
      await tester.pumpAndSettle();
      expect(find.text('panel'), findsOneWidget);

      await tester.tap(find.byType(InkWell));
      await tester.pumpAndSettle();
      expect(focused, isFalse);
      expect(find.text('panel'), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });
}
