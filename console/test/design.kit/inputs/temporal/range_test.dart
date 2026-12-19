import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/inputs/temporal/range.dart' as temporal;
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  final begin = DateTime(2027, 1, 15, 8).toUtc();
  final end = DateTime(2027, 3, 20, 17).toUtc();

  group('Range', () {
    testWidgets('shows the begin and the end', (tester) async {
      await tester.pumpApp(Scaffold(body: temporal.Range(value: timex.Range(begin, end), layout: '2006/01/02')));
      await tester.pumpAndSettle();

      expect(find.byType(OutlinedButton), findsNWidgets(2));
      expect(find.text('01'), findsOneWidget);
      expect(find.text('03'), findsOneWidget);
    });

    testWidgets('editing the begin keeps the end', (tester) async {
      timex.Range? changed;
      await tester.pumpApp(
        Scaffold(
          body: temporal.Range(
            value: timex.Range(begin, end),
            layout: '2006/01/02',
            onChanged: (v) => changed = v,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton).first);
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).at(2), '10');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, timex.Range(DateTime(2027, 1, 10, 8).toUtc(), end));
    });

    testWidgets('editing the end keeps the begin', (tester) async {
      timex.Range? changed;
      await tester.pumpApp(
        Scaffold(
          body: temporal.Range(
            value: timex.Range(begin, end),
            layout: '2006/01/02',
            onChanged: (v) => changed = v,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton).last);
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).at(1), '04');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(changed, timex.Range(begin, DateTime(2027, 4, 20, 17).toUtc()));
    });

    testWidgets('onFocus gets the begin or the end that was pressed', (tester) async {
      final focused = <DateTime>[];
      await tester.pumpApp(
        Scaffold(
          body: temporal.Range(value: timex.Range(begin, end), layout: '2006/01/02', onFocus: focused.add),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byType(OutlinedButton).last);
      await tester.pumpAndSettle();

      expect(focused, [end]);
    });
  });
}
