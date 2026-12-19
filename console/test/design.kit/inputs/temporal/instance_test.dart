import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/inputs/temporal/instance.dart' as temporal;
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  // local fields, so the tests do not depend on the timezone.
  final value = DateTime(2027, 1, 15, 12, 30, 45).toUtc();

  group('Instance', () {
    testWidgets('shows the value in local time', (tester) async {
      await tester.pumpApp(Scaffold(body: temporal.Instance(value: value, layout: '2006/01/02 15:04:05')));
      await tester.pumpAndSettle();

      for (final s in ['2027', '01', '15', '12', '30', '45']) {
        expect(find.text(s), findsWidgets, reason: s);
      }
      expect(find.byType(TextFormField), findsNothing);
    });

    testWidgets('shows nothing for inf and neginf', (tester) async {
      await tester.pumpApp(
        Scaffold(
          body: Column(
            children: [
              temporal.Instance(value: timex.inf),
              temporal.Instance(value: timex.neginf),
            ],
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byType(TextFormField), findsNothing);
      expect(find.byType(OutlinedButton), findsNWidgets(2));
    });

    testWidgets('shows the inf and ninf widgets given inside the button', (tester) async {
      await tester.pumpApp(
        Scaffold(
          body: Column(
            children: [
              temporal.Instance(value: timex.inf, inf: const Text('end'), ninf: const Text('start')),
              temporal.Instance(value: timex.neginf, inf: const Text('end'), ninf: const Text('start')),
            ],
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.descendant(of: find.byType(OutlinedButton), matching: find.text('end')), findsOneWidget);
      expect(find.descendant(of: find.byType(OutlinedButton), matching: find.text('start')), findsOneWidget);
    });

    testWidgets('pressing it swaps the display for a box per part', (tester) async {
      DateTime? focused;
      await tester.pumpApp(
        Scaffold(body: temporal.Instance(value: value, layout: '2006/01/02', onFocus: (v) => focused = v)),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();

      expect(find.byType(TextFormField), findsNWidgets(3));
      expect(focused, value);
    });

    testWidgets('return commits the edited part in utc', (tester) async {
      DateTime? changed;
      await tester.pumpApp(
        Scaffold(body: temporal.Instance(value: value, layout: '2006/01/02 15:04:05', onChanged: (v) => changed = v)),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).at(1), '03');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, DateTime(2027, 3, 15, 12, 30, 45).toUtc());
      expect(changed!.isUtc, isTrue);
      expect(find.byType(TextFormField), findsNothing);
    });

    testWidgets('a part that does not exist shows an error and keeps the value', (tester) async {
      DateTime? changed;
      await tester.pumpApp(
        Scaffold(body: temporal.Instance(value: value, layout: '2006/01/02', onChanged: (v) => changed = v)),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).at(1), '13');
      await tester.pumpAndSettle();

      expect(find.textContaining('not a valid month'), findsOneWidget);

      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, value);
    });

    testWidgets('escape leaves edit mode without committing', (tester) async {
      DateTime? changed;
      await tester.pumpApp(
        Scaffold(body: temporal.Instance(value: value, layout: '2006/01/02', onChanged: (v) => changed = v)),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).at(1), '03');
      await tester.sendKeyEvent(LogicalKeyboardKey.escape);
      await tester.pumpAndSettle();

      expect(find.byType(TextFormField), findsNothing);
      expect(changed, isNull);
    });

    testWidgets('editing never and always starts from the epoch', (tester) async {
      DateTime? changed;
      await tester.pumpApp(
        Scaffold(body: temporal.Instance(value: timex.neginf, layout: '2006', onChanged: (v) => changed = v)),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      final box = tester.widget<TextFormField>(find.byType(TextFormField));
      expect(box.initialValue, DateTime.fromMillisecondsSinceEpoch(0).year.toString());

      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, DateTime.fromMillisecondsSinceEpoch(0).toUtc());
    });

    testWidgets('the meridiem button flips am and pm', (tester) async {
      DateTime? changed;
      await tester.pumpApp(
        Scaffold(
          body: temporal.Instance(
            value: DateTime(2027, 1, 15, 13, 30).toUtc(),
            layout: '03:04 PM',
            onChanged: (v) => changed = v,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      expect(find.widgetWithText(TextButton, 'PM'), findsOneWidget);

      await tester.tap(find.widgetWithText(TextButton, 'PM'));
      await tester.pumpAndSettle();
      expect(find.widgetWithText(TextButton, 'AM'), findsOneWidget);

      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, DateTime(2027, 1, 15, 1, 30).toUtc());
    });

    testWidgets('year and month edit only their part', (tester) async {
      DateTime? changed;
      await tester.pumpApp(
        Scaffold(
          body: Column(
            children: [
              temporal.Instance.year(value: value, onChanged: (v) => changed = v),
              temporal.Instance.month(value: value, onChanged: (v) => changed = v),
            ],
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton).first);
      await tester.pumpAndSettle();
      expect(find.byType(TextFormField), findsOneWidget);
      await tester.enterText(find.byType(TextFormField), '2030');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();
      expect(changed, DateTime(2030, 1, 15, 12, 30, 45).toUtc());

      await tester.tap(find.byType(OutlinedButton).last);
      await tester.pumpAndSettle();
      expect(find.byType(TextFormField), findsOneWidget);
      await tester.enterText(find.byType(TextFormField), '06');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();
      expect(changed, DateTime(2027, 6, 15, 12, 30, 45).toUtc());
    });
  });
}
