import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/inputs/temporal/calendar.dart' as temporal;
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  final value = DateTime(2027, 1, 15, 13, 30, 45).toUtc();

  group('Calendar', () {
    testWidgets('shows the date and the calendar button', (tester) async {
      await tester.pumpApp(Scaffold(body: temporal.Calendar(value: value)));
      await tester.pumpAndSettle();

      expect(find.text('2027'), findsOneWidget);
      expect(find.byIcon(Icons.calendar_today), findsOneWidget);
      expect(find.byType(CalendarDatePicker), findsNothing);
    });

    testWidgets('the date can be typed', (tester) async {
      DateTime? changed;
      await tester.pumpApp(Scaffold(body: temporal.Calendar(value: value, onChanged: (v) => changed = v)));
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton).first);
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).at(2), '20');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, DateTime(2027, 1, 20, 13, 30, 45).toUtc());
    });

    testWidgets('the button opens the calendar, a day picked keeps the time of day', (tester) async {
      DateTime? changed;
      await tester.pumpApp(Scaffold(body: temporal.Calendar(value: value, onChanged: (v) => changed = v)));
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.calendar_today));
      await tester.pumpAndSettle();
      expect(find.byType(CalendarDatePicker), findsOneWidget);

      await tester.tap(find.descendant(of: find.byType(CalendarDatePicker), matching: find.text('20')));
      await tester.pumpAndSettle();

      expect(changed, DateTime(2027, 1, 20, 13, 30, 45).toUtc());
      expect(find.byType(CalendarDatePicker), findsNothing);
    });

    testWidgets('the calendar opens on the nearest day for never and always', (tester) async {
      await tester.pumpApp(
        Scaffold(
          body: Column(
            children: [
              temporal.Calendar(value: timex.neginf),
              temporal.Calendar(value: timex.inf),
            ],
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.calendar_today).first);
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(find.byType(CalendarDatePicker), findsOneWidget);
      final picker = tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker));
      // never opens on today, the edge only has the one selectable day.
      expect(DateUtils.dateOnly(picker.initialDate!), DateUtils.dateOnly(DateTime.now()));
    });

    testWidgets('the days the calendar offers are limited', (tester) async {
      await tester.pumpApp(
        Scaffold(
          body: temporal.Calendar(
            value: value,
            firstDate: DateTime(2027, 1, 10),
            lastDate: DateTime(2027, 1, 20),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.calendar_today));
      await tester.pumpAndSettle();

      final picker = tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker));
      expect(picker.firstDate, DateTime(2027, 1, 10));
      expect(picker.lastDate, DateTime(2027, 1, 20));
    });
  });
}
