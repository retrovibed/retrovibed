import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/inputs/temporal/range.calendar.dart' as temporal;
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  final begin = DateTime(2027, 1, 15, 8).toUtc();
  final end = DateTime(2027, 3, 20, 17).toUtc();

  group('RangeCalendar', () {
    testWidgets('has a calendar for the begin and one for the end', (tester) async {
      await tester.pumpApp(Scaffold(body: temporal.RangeCalendar(value: timex.Range(begin, end))));
      await tester.pumpAndSettle();

      expect(find.byIcon(Icons.calendar_today), findsNWidgets(2));
    });

    testWidgets('picking the begin keeps the end', (tester) async {
      timex.Range? changed;
      await tester.pumpApp(
        Scaffold(body: temporal.RangeCalendar(value: timex.Range(begin, end), onChanged: (v) => changed = v)),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.calendar_today).first);
      await tester.pumpAndSettle();
      await tester.tap(find.descendant(of: find.byType(CalendarDatePicker), matching: find.text('20')));
      await tester.pumpAndSettle();

      expect(changed, timex.Range(DateTime(2027, 1, 20, 8).toUtc(), end));
    });

    testWidgets('picking the end keeps the begin', (tester) async {
      timex.Range? changed;
      await tester.pumpApp(
        Scaffold(body: temporal.RangeCalendar(value: timex.Range(begin, end), onChanged: (v) => changed = v)),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.calendar_today).last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('25'));
      await tester.pumpAndSettle();

      expect(changed, timex.Range(begin, DateTime(2027, 3, 25, 17).toUtc()));
    });

    testWidgets('both calendars offer the same days', (tester) async {
      await tester.pumpApp(
        Scaffold(
          body: temporal.RangeCalendar(
            value: timex.Range(begin, end),
            firstDate: DateTime(2027, 1, 1),
            lastDate: DateTime(2027, 12, 31),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.calendar_today).last);
      await tester.pumpAndSettle();

      final picker = tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker));
      expect(picker.firstDate, DateTime(2027, 1, 1));
      expect(picker.lastDate, DateTime(2027, 12, 31));
    });
  });
}
