import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/inputs/temporal/duration.dart' as temporal;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('Duration', () {
    testWidgets('shows the largest part as the total', (tester) async {
      await tester.pumpApp(Scaffold(body: temporal.Duration(value: const Duration(hours: 100, minutes: 5))));
      await tester.pumpAndSettle();

      expect(find.text('100'), findsOneWidget);
      expect(find.text('05'), findsWidgets);
    });

    testWidgets('shows the sign and the fraction when the layout has them', (tester) async {
      await tester.pumpApp(
        Scaffold(
          body: temporal.Duration(value: const Duration(hours: -1, milliseconds: -120), layout: '±15:04:05.000'),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('-'), findsOneWidget);
      expect(find.text('01'), findsOneWidget);
      expect(find.text('120'), findsOneWidget);
    });

    testWidgets('splits the total over the days the layout has', (tester) async {
      await tester.pumpApp(
        Scaffold(body: temporal.Duration(value: const Duration(hours: 26, minutes: 30), layout: '02d 15h 04m')),
      );
      await tester.pumpAndSettle();

      expect(find.text('01'), findsOneWidget);
      expect(find.text('02'), findsOneWidget);
      expect(find.text('30'), findsOneWidget);
    });

    testWidgets('pressing it swaps the display for a box per part', (tester) async {
      Duration? focused;
      await tester.pumpApp(
        Scaffold(
          body: temporal.Duration(
            value: const Duration(hours: 1, minutes: 30),
            onFocus: (v) => focused = v,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();

      expect(find.byType(TextFormField), findsNWidgets(3));
      expect(focused, const Duration(hours: 1, minutes: 30));
    });

    testWidgets('a part typed past what it holds carries into the larger ones', (tester) async {
      Duration? changed;
      await tester.pumpApp(
        Scaffold(
          body: temporal.Duration(value: const Duration(hours: 1, minutes: 30), onChanged: (v) => changed = v),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).at(1), '75');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, const Duration(hours: 2, minutes: 15));
      expect(find.byType(TextFormField), findsNothing);
    });

    testWidgets('the largest part is not capped', (tester) async {
      Duration? changed;
      await tester.pumpApp(
        Scaffold(
          body: temporal.Duration(value: const Duration(hours: 1), onChanged: (v) => changed = v),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).first, '250');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, const Duration(hours: 250));
    });

    testWidgets('the sign button flips the sign', (tester) async {
      Duration? changed;
      await tester.pumpApp(
        Scaffold(
          body: temporal.Duration(
            value: const Duration(hours: 1, minutes: 30),
            layout: '±15:04:05',
            onChanged: (v) => changed = v,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(TextButton, '+'));
      await tester.pumpAndSettle();
      expect(find.widgetWithText(TextButton, '-'), findsOneWidget);

      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, const Duration(hours: -1, minutes: -30));
    });

    testWidgets('editing keeps the sign when the layout has none', (tester) async {
      Duration? changed;
      await tester.pumpApp(
        Scaffold(
          body: temporal.Duration(
            value: const Duration(hours: -1, minutes: -30),
            onChanged: (v) => changed = v,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).at(1), '45');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, const Duration(hours: -1, minutes: -45));
    });
  });
}
