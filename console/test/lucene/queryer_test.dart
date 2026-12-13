import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/design.kit/inputs/date.dart';
import 'package:retrovibed/design.kit/inputs/date.range.dart';
import 'package:retrovibed/lucene.dart' as lucene;
import 'package:retrovibed/lucene/parser.results.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Queryer renders', () {
    testWidgets('shows search hint text', (tester) async {
      await tester.pumpApp(lucene.Queryer((_) {}, []));
      await tester.pumpAndSettle();

      expect(find.text('Search… (@ for filters)'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders no chips initially', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.Boolean('hd', false, false, (_) {})]),
      );
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerFilterChip), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });

  group('Queryer autocomplete dropdown', () {
    testWidgets('typing @ shows field suggestions', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (_) {}),
          lucene.Boolean('completed', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pump();

      expect(find.text('hd'), findsOneWidget);
      expect(find.text('completed'), findsOneWidget);
    });

    testWidgets('typing @h narrows to matching fields', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (_) {}),
          lucene.Boolean('completed', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@h');
      await tester.pump();

      expect(find.text('hd'), findsOneWidget);
      expect(find.text('completed'), findsNothing);
    });

    testWidgets('no matching prefix shows no dropdown', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.Boolean('hd', false, false, (_) {})]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@z');
      await tester.pump();

      expect(find.text('hd'), findsNothing);
    });

    testWidgets('escape key closes dropdown', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.Boolean('hd', false, false, (_) {})]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pump();
      expect(find.text('hd'), findsOneWidget);

      await tester.sendKeyEvent(LogicalKeyboardKey.escape);
      await tester.pump();
      expect(find.text('hd'), findsNothing);
    });
  });

  group('Queryer chip management', () {
    testWidgets('tapping Boolean suggestion adds chip', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.Boolean('hd', false, false, (_) {})]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();

      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);
    });

    testWidgets('tapping Boolean suggestion clears @ token from text field', (
      tester,
    ) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.Boolean('hd', false, false, (_) {})]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();

      final controller = tester.widget<TextField>(find.byType(TextField)).controller;
      expect(controller?.text ?? '', isNot(contains('@')));
    });

    testWidgets('deleting a chip removes it', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.Boolean('hd', false, false, (_) {})]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      await tester.tap(find.byIcon(Icons.close));
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerFilterChip), findsNothing);
    });

    testWidgets('deleted chip field reappears in suggestions', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.Boolean('hd', false, false, (_) {})]),
      );
      await tester.pumpAndSettle();

      // Add the chip.
      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      // Delete the chip.
      await tester.tap(find.byIcon(Icons.close));
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsNothing);

      // Field should be available again in suggestions.
      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      expect(find.text('hd'), findsOneWidget);
    });

    testWidgets(
      'committed non-autocomplete field does not reappear in suggestions',
      (tester) async {
        await tester.pumpApp(
          lucene.Queryer((_) {}, [
            lucene.Elapsed.auto('runtime', Duration.zero, (_) {}),
            lucene.Boolean('hd', false, false, (_) {}),
          ]),
        );
        await tester.pumpAndSettle();

        // Commit runtime by typing @runtime: then selecting the first value
        // suggestion (Enter on highlighted first preset).
        await tester.enterText(find.byType(TextField), '@runtime:');
        await tester.pumpAndSettle();
        await tester.sendKeyEvent(LogicalKeyboardKey.enter);
        await tester.pumpAndSettle();
        expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

        // Re-open suggestions — runtime must not appear.
        await tester.enterText(find.byType(TextField), '@');
        await tester.pumpAndSettle();

        expect(find.text('hd'), findsOneWidget);
        expect(
          tester.widgetList<ListTile>(find.byType(ListTile)).map((t) {
            final text = t.title;
            return text is Text ? text.data : null;
          }),
          isNot(contains('runtime')),
        );
      },
    );

    testWidgets('each field can only appear once as a chip', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (_) {}),
          lucene.Boolean('completed', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      // Add hd chip.
      await tester.enterText(find.byType(TextField), '@');
      await tester.pump();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();
      expect(find.text('hd'), findsOneWidget);
      await tester.pumpAndSettle();

      // Open dropdown again — hd should not appear.
      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();

      // 'completed' is the only suggestion; 'hd' appears only in its chip.
      expect(find.text('completed'), findsOneWidget);
      expect(find.text('hd'), findsOneWidget); // chip label, not a suggestion
    });
  });

  group('Queryer mode management', () {
    testWidgets('first backspace on empty field highlights the mode without removing it', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Mode('hd', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerMode), findsOneWidget);

      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerMode), findsOneWidget);
      final focusWidget = tester.widget<Focus>(
        find.descendant(of: find.byType(lucene.QueryerMode), matching: find.byType(Focus)),
      );
      expect(focusWidget.focusNode?.hasFocus, isTrue);
    });

    testWidgets('second backspace while the mode is highlighted removes it', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Mode('hd', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();

      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerMode), findsNothing);
    });

    testWidgets('delete key never clears the search mode', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Mode('hd', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();

      await tester.sendKeyEvent(LogicalKeyboardKey.delete);
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerMode), findsOneWidget);

      // Still inert once the mode chip is highlighted via backspace.
      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.delete);
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerMode), findsOneWidget);
    });

    testWidgets('backspace on non-empty field does not remove the active mode', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Mode('hd', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerMode), findsOneWidget);

      await tester.enterText(find.byType(TextField), 'batman');
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerMode), findsOneWidget);
    });

    testWidgets('clearing the highlighted mode invokes onQuery with the current text', (tester) async {
      String? emitted;
      await tester.pumpApp(
        lucene.Queryer((q) => emitted = q, [
          lucene.Mode('hd', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();

      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();

      expect(emitted, '');
    });

    testWidgets('clearing the highlighted mode refocuses the search field', (tester) async {
      final focusNode = FocusNode();
      addTearDown(focusNode.dispose);
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Mode('hd', false, false, (_) {}),
        ], focusNode: focusNode),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();

      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();

      expect(focusNode.hasFocus, isTrue);
    });

    testWidgets('long press on the mode chip removes the active mode', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Mode('hd', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerMode), findsOneWidget);

      await tester.longPress(find.byType(lucene.QueryerMode));
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerMode), findsNothing);
    });

    testWidgets('deleted mode field reappears in suggestions', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Mode('hd', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();

      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      expect(find.text('hd'), findsOneWidget);
    });
  });

  group('Queryer onQuery callback', () {
    testWidgets('refocuses search box after onSubmitted', (tester) async {
      final focusNode = FocusNode();
      addTearDown(focusNode.dispose);
      await tester.pumpApp(lucene.Queryer((_) {}, [], focusNode: focusNode));
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'hello');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(focusNode.hasFocus, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('submitting free text calls onQuery', (tester) async {
      String? emitted;
      await tester.pumpApp(lucene.Queryer((q) => emitted = q, []));
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'hello world');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pump();

      expect(emitted, 'hello world');
    });

    testWidgets('query combines chips and free text', (tester) async {
      String emitted = "";
      await tester.pumpApp(
        lucene.Queryer((q) => emitted += q, [
          lucene.Boolean.auto('hd', false, (v) {
            emitted += "hd:true|";
          }),
        ]),
      );
      await tester.pumpAndSettle();

      // Add chip.
      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();

      // Type free text and submit.
      await tester.enterText(find.byType(TextField), 'batman');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(emitted, equals('hd:true|batman'));
    });
  });

  group('Queryer field setters', () {
    testWidgets('adding Boolean chip calls setter with true', (tester) async {
      bool? captured;
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (v) => captured = v),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();

      expect(captured, isTrue);
    });

    testWidgets('removing Boolean chip resets setter to defaultValue', (
      tester,
    ) async {
      bool? captured;
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (v) => captured = v),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.close));
      await tester.pumpAndSettle();

      expect(captured, isFalse); // reset to defaultValue
    });

    testWidgets('free text submit does not call field setters', (tester) async {
      bool? captured;
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (v) => captured = v),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'batman');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pump();

      expect(captured, isNull);
    });
  });

  group('Queryer keyboard navigation', () {
    testWidgets('first suggestion is highlighted by default', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (_) {}),
          lucene.Boolean('completed', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pump();

      final tiles = tester.widgetList<ListTile>(find.byType(ListTile)).toList();
      expect(tiles.first.selected, isTrue);
      expect(tiles.last.selected, isFalse);
      expect(tester.takeException(), isNull);
    });

    testWidgets('arrow down cycles to next suggestion', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (_) {}),
          lucene.Boolean('completed', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pump();

      await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await tester.pump();

      final tiles = tester.widgetList<ListTile>(find.byType(ListTile)).toList();
      expect(tiles.first.selected, isFalse);
      expect(tiles.last.selected, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('arrow up wraps to last suggestion from first', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (_) {}),
          lucene.Boolean('completed', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pump();

      await tester.sendKeyEvent(LogicalKeyboardKey.arrowUp);
      await tester.pump();

      final tiles = tester.widgetList<ListTile>(find.byType(ListTile)).toList();
      expect(tiles.first.selected, isFalse);
      expect(tiles.last.selected, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('arrow down wraps back to first suggestion from last', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (_) {}),
          lucene.Boolean('completed', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pump();

      // Two arrow downs wraps back to first.
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await tester.pump();

      final tiles = tester.widgetList<ListTile>(find.byType(ListTile)).toList();
      expect(tiles.first.selected, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('enter selects the highlighted suggestion', (tester) async {
      bool? captured;
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (v) => captured = v),
          lucene.Boolean('completed', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();

      // First suggestion (hd) is highlighted by default — press Enter to select.
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);
      expect(captured, isTrue);
    });

    testWidgets('enter selects second suggestion after arrow down', (tester) async {
      bool? captured;
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (_) {}),
          lucene.Boolean('completed', false, false, (v) => captured = v),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();

      await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);
      expect(captured, isTrue);
    });

    testWidgets('highlight resets to first when suggestions change', (
      tester,
    ) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Boolean('hd', false, false, (_) {}),
          lucene.Boolean('completed', false, false, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pump();
      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.pump();

      // Narrow the list — second item disappears, index should reset.
      await tester.enterText(find.byType(TextField), '@h');
      await tester.pump();

      final tiles = tester.widgetList<ListTile>(find.byType(ListTile)).toList();
      expect(tiles.first.selected, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('enter submits query when no suggestions are shown', (
      tester,
    ) async {
      String? emitted;
      await tester.pumpApp(lucene.Queryer((q) => emitted = q, []));
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'hello world');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(emitted, 'hello world');
      expect(tester.takeException(), isNull);
    });
  });

  group('Queryer Value state Timestamp', () {
    testWidgets('pressing enter after picking a date commits chip', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Timestamp.auto('published', timex.epoch, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@published:');
      await tester.pumpAndSettle();
      expect(find.byType(CalendarDatePicker), findsOneWidget);

      // Pick a date.
      tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker)).onDateChanged.call(DateTime(2025, 6, 1));
      await tester.pump();

      // Enter should commit the pending value as a chip.
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('enter is not consumed by queryer when no suggestions shown', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Timestamp.auto('published', timex.epoch, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@published:');
      await tester.pumpAndSettle();
      expect(find.byType(CalendarDatePicker), findsOneWidget);
      expect(find.byType(YearPicker), findsNothing);

      // Tap the mode toggle (the month/year label InkWell) to open year picker.
      // If the queryer were consuming Enter, the year picker would not open.
      await tester.tap(find.bySemanticsLabel(RegExp(r'Select year')));
      await tester.pumpAndSettle();
      expect(find.byType(YearPicker), findsOneWidget);

      // Press Enter inside the year picker — queryer must not consume it.
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    });
  });

  group('Queryer chip editing', () {
    testWidgets('Timestamp edit panel stays open after picking a date', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Timestamp.auto('published', timex.epoch, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      // Commit a Timestamp chip.
      await tester.enterText(find.byType(TextField), '@published:');
      await tester.pumpAndSettle();
      tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker)).onDateChanged.call(DateTime(2025, 6, 1));
      await tester.pump();
      final ctrl = tester.widget<TextField>(find.byType(TextField)).controller!;
      ctrl.selection = const TextSelection.collapsed(offset: 0);
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      // Open the edit panel via chip press.
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();
      expect(find.byType(CalendarDatePicker), findsOneWidget);

      // Pick a different date — the panel must remain open.
      tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker)).onDateChanged.call(DateTime(2025, 7, 15));
      await tester.pump();

      expect(find.byType(CalendarDatePicker), findsOneWidget, reason: 'edit panel must stay open after picking a date');
      expect(tester.takeException(), isNull);
    });

    testWidgets('enter accepts date and closes Timestamp edit panel', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Timestamp.auto('published', timex.epoch, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      // Commit a Timestamp chip.
      await tester.enterText(find.byType(TextField), '@published:');
      await tester.pumpAndSettle();
      tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker)).onDateChanged.call(DateTime(2025, 6, 1));
      await tester.pump();
      final ctrl = tester.widget<TextField>(find.byType(TextField)).controller!;
      ctrl.selection = const TextSelection.collapsed(offset: 0);
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      // Open the edit panel via chip press.
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();
      expect(find.byType(CalendarDatePicker), findsOneWidget);

      // Pick a different date.
      tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker)).onDateChanged.call(DateTime(2025, 7, 15));
      await tester.pump();

      // Press Enter — should accept the picked date and close the panel.
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();

      expect(
        find.byType(CalendarDatePicker),
        findsNothing,
        reason: 'edit panel must close after Enter accepts the date',
      );
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('tab after closing Timestamp edit panel does not throw', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Timestamp.auto('published', timex.epoch, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      // Show the Timestamp render widget (CalendarDatePicker) by typing @published:
      await tester.enterText(find.byType(TextField), '@published:');
      await tester.pumpAndSettle();
      expect(find.byType(CalendarDatePicker), findsOneWidget);

      // Pick a date — DateInput buffers and commits via deactivate when the
      // Value state's render widget is removed. Clearing the field exits Value.
      tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker)).onDateChanged.call(DateTime(2025, 6, 1));
      await tester.pump();
      // Exit Value state by moving cursor before the @ anchor.
      final ctrl = tester.widget<TextField>(find.byType(TextField)).controller!;
      ctrl.selection = const TextSelection.collapsed(offset: 0);
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      // Open the edit panel via chip press.
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();
      expect(find.byType(CalendarDatePicker), findsOneWidget);

      // Close the edit panel by pressing the chip again (toggle).
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();
      expect(find.byType(CalendarDatePicker), findsNothing);

      // Tab focus traversal must not throw after the panel is removed.
      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    });
  });

  group('Queryer chip editing focus', () {
    testWidgets('opening a Timestamp chip focuses the DateInput editor, not a dead wrapper node', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Timestamp.auto('published', timex.epoch, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      // Commit a Timestamp chip.
      await tester.enterText(find.byType(TextField), '@published:');
      await tester.pumpAndSettle();
      tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker)).onDateChanged.call(DateTime(2025, 6, 1));
      await tester.pump();
      final ctrl = tester.widget<TextField>(find.byType(TextField)).controller!;
      ctrl.selection = const TextSelection.collapsed(offset: 0);
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      // Open the edit panel via chip press.
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();
      expect(find.byType(CalendarDatePicker), findsOneWidget);

      // Focus must land somewhere inside the DateInput editor (its wrapping
      // Focus(autofocus: true)) — not on the Queryer-level FocusScope wrapper
      // that has no interactive content of its own. CalendarDatePicker's
      // internal day grid only becomes reachable once real focus is anchored
      // inside the editor and the user tabs into it.
      final dateInputElement = tester.element(find.byType(DateInput));
      final focusedContext = tester.binding.focusManager.primaryFocus?.context;
      bool isFocusWithinDateInput = false;
      focusedContext?.visitAncestorElements((el) {
        if (el == dateInputElement) {
          isFocusWithinDateInput = true;
          return false;
        }
        return true;
      });

      expect(isFocusWithinDateInput, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('opening a DateRange chip focuses the calendar, not the begin-date button', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.DateRange.auto('released', timex.Range.everything(), (_) {}),
        ]),
        physicalSize: const Size(800, 900),
      );
      await tester.pumpAndSettle();

      // Commit a DateRange chip via a preset suggestion, mirroring the
      // Boolean-suggestion commit flow above.
      await tester.enterText(find.byType(TextField), '@released:');
      await tester.pumpAndSettle();
      expect(find.text('last 7 days'), findsOneWidget);
      await tester.tap(find.text('last 7 days'));
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      // Open the edit panel via chip press.
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();
      expect(find.byType(DateRangeInput), findsOneWidget);

      // The calendar itself — not the begin-date button — is the autofocus
      // target (DateRangeInput wraps its picker in Focus(autofocus: true)).
      final calendarWrapper = find
          .ancestor(
            of: find.byType(CalendarDatePicker),
            matching: find.descendant(
              of: find.byType(DateRangeInput),
              matching: find.byType(Focus),
            ),
          )
          .last;
      final calendarWrapperElement = tester.element(calendarWrapper);
      final focusedContext = tester.binding.focusManager.primaryFocus?.context;
      bool isFocusWithinCalendar = focusedContext == calendarWrapperElement;
      focusedContext?.visitAncestorElements((el) {
        if (el == calendarWrapperElement) {
          isFocusWithinCalendar = true;
          return false;
        }
        return true;
      });

      expect(isFocusWithinCalendar, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('tab/shift+tab move focus through an open DateRange chip editor', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.DateRange.auto('released', timex.Range.everything(), (_) {}),
        ]),
        physicalSize: const Size(800, 900),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@released:');
      await tester.pumpAndSettle();
      await tester.tap(find.text('last 7 days'));
      await tester.pumpAndSettle();
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();

      String? tooltip() =>
          tester.binding.focusManager.primaryFocus?.context?.findAncestorWidgetOfExactType<Tooltip>()?.message;
      String? debugLabel() => tester.binding.focusManager.primaryFocus?.debugLabel;

      // calendar (autofocus) → month/year header → prev month → next month → day grid
      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.pumpAndSettle();
      expect(tooltip(), isNull, reason: 'month/year header has no tooltip');

      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.pumpAndSettle();
      expect(tooltip(), 'Previous month');

      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.pumpAndSettle();
      expect(tooltip(), 'Next month');

      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.pumpAndSettle();
      final label = debugLabel() ?? '';
      expect(label.startsWith('Day') || label == 'Day Grid', isTrue, reason: 'expected day grid, got $label');

      // Shift+Tab back to "Next month" — Tab must not be a dead end in
      // either direction once inside an open field editor.
      await tester.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);
      await tester.pumpAndSettle();
      expect(tooltip(), 'Next month');

      expect(tester.takeException(), isNull);
    });

    testWidgets('tab escapes the picker to reach preset suggestions while typing a DateRange value', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.DateRange.auto('released', timex.Range.everything(), (_) {}),
        ]),
        physicalSize: const Size(800, 900),
      );
      await tester.pumpAndSettle();

      // Typing "@released:" shows the calendar *and* the preset suggestion
      // list at once (DateRange always has presets) — Tab must be able to
      // leave the calendar's own closed-loop traversal to reach them rather
      // than cycling begin/end/header/day-grid forever.
      await tester.enterText(find.byType(TextField), '@released:');
      await tester.pumpAndSettle();
      expect(find.text('last 7 days'), findsOneWidget);

      bool focusIsWithinListTile() {
        final ctx = tester.binding.focusManager.primaryFocus?.context;
        if (ctx == null) return false;
        bool found = ctx.widget.runtimeType == ListTile;
        ctx.visitAncestorElements((el) {
          if (el.widget.runtimeType == ListTile) {
            found = true;
            return false;
          }
          return true;
        });
        return found;
      }

      bool reachedSuggestion = false;
      for (var i = 0; i < 8 && !reachedSuggestion; i++) {
        await tester.sendKeyEvent(LogicalKeyboardKey.tab);
        await tester.pumpAndSettle();
        reachedSuggestion = focusIsWithinListTile();
      }

      expect(reachedSuggestion, isTrue, reason: 'Tab never reached a suggestion list item');
      expect(tester.takeException(), isNull);
    });

    testWidgets('arrow keys still cycle the suggestion highlight once focus has tabbed into the list', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.DateRange.auto('released', timex.Range.everything(), (_) {}),
        ]),
        physicalSize: const Size(800, 900),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@released:');
      await tester.pumpAndSettle();

      bool focusIsWithinListTile() {
        final ctx = tester.binding.focusManager.primaryFocus?.context;
        if (ctx == null) return false;
        bool found = ctx.widget.runtimeType == ListTile;
        ctx.visitAncestorElements((el) {
          if (el.widget.runtimeType == ListTile) {
            found = true;
            return false;
          }
          return true;
        });
        return found;
      }

      // Tab past the calendar (closed-loop within it, then escapes via
      // parentScope) until focus lands on a suggestion list item.
      bool reachedSuggestion = false;
      for (var i = 0; i < 8 && !reachedSuggestion; i++) {
        await tester.sendKeyEvent(LogicalKeyboardKey.tab);
        await tester.pumpAndSettle();
        reachedSuggestion = focusIsWithinListTile();
      }
      expect(reachedSuggestion, isTrue);

      final selectedBefore = tester.widgetList<ListTile>(find.byType(ListTile)).map((t) => t.selected).toList();

      // Arrow keys must still cycle the highlight here — the search-box-only
      // guard shouldn't block cycling once focus is inside the list itself.
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await tester.pumpAndSettle();

      final selectedAfter = tester.widgetList<ListTile>(find.byType(ListTile)).map((t) => t.selected).toList();
      expect(selectedAfter, isNot(equals(selectedBefore)));
      expect(tester.takeException(), isNull);
    });

    testWidgets('arrow keys navigate the calendar day grid once focus has left the search box', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.DateRange.auto('released', timex.Range.everything(), (_) {}),
        ]),
        physicalSize: const Size(800, 900),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@released:');
      await tester.pumpAndSettle();
      await tester.tap(find.text('last 7 days'));
      await tester.pumpAndSettle();
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();

      // Tab from the autofocused calendar into the day grid.
      for (var i = 0; i < 4; i++) {
        await tester.sendKeyEvent(LogicalKeyboardKey.tab);
        await tester.pumpAndSettle();
      }
      final startLabel = tester.binding.focusManager.primaryFocus?.debugLabel ?? '';
      expect(startLabel, startsWith('Day'));

      // ArrowRight must move within the day grid — not get swallowed as a
      // suggestion-list-cycle key (there's no suggestion dropdown open here).
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowRight);
      await tester.pumpAndSettle();

      final afterLabel = tester.binding.focusManager.primaryFocus?.debugLabel ?? '';
      expect(afterLabel, startsWith('Day'));
      expect(afterLabel, isNot(equals(startLabel)));
      expect(tester.takeException(), isNull);
    });

    testWidgets(
      'pressing enter on a focused chevron while editing a committed DateRange chip navigates, not closes',
      (tester) async {
        await tester.pumpApp(
          lucene.Queryer((_) {}, [
            lucene.DateRange.auto('released', timex.Range.everything(), (_) {}),
          ]),
          physicalSize: const Size(800, 900),
        );
        await tester.pumpAndSettle();

        await tester.enterText(find.byType(TextField), '@released:');
        await tester.pumpAndSettle();
        await tester.tap(find.text('last 7 days'));
        await tester.pumpAndSettle();

        // Open the already-committed chip's editor.
        await tester.tap(find.byType(lucene.QueryerFilterChip));
        await tester.pumpAndSettle();
        expect(find.byType(CalendarDatePicker), findsOneWidget);

        // A pending change is required to reach _editFilter's own
        // Enter-closes-the-editor handling at all.
        tester.widget<CalendarDatePicker>(find.byType(CalendarDatePicker)).onDateChanged(DateTime(2025, 6, 1));
        await tester.pumpAndSettle();

        // Tab: calendar -> month/year header -> prev month -> next month
        for (int i = 0; i < 3; i++) {
          await tester.sendKeyEvent(LogicalKeyboardKey.tab);
          await tester.pump();
        }
        final focusedTooltip = tester.binding.focusManager.primaryFocus?.context
            ?.findAncestorWidgetOfExactType<Tooltip>()
            ?.message;
        expect(focusedTooltip, 'Next month');

        await tester.sendKeyEvent(LogicalKeyboardKey.enter);
        await tester.pumpAndSettle();

        expect(
          find.byType(CalendarDatePicker),
          findsOneWidget,
          reason: 'Enter on the chevron should navigate the month, not close the editor',
        );

        // Close the editor before the test ends so a stray postframe commit
        // isn't left pending.
        await tester.tap(find.byType(lucene.QueryerFilterChip));
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
      },
    );

    // Note: arrow keys continuing to cycle field-name suggestions while the
    // search box has focus is already covered by the 'Queryer keyboard
    // navigation' group above (e.g. 'arrow down cycles to next suggestion').

    testWidgets(
      'pressing enter after manually picking begin and end dates commits the picked range, not the first preset',
      (tester) async {
        await tester.pumpApp(
          lucene.Queryer((_) {}, [
            lucene.DateRange.auto('released', timex.Range.everything(), (_) {}),
          ]),
          physicalSize: const Size(800, 900),
        );
        await tester.pumpAndSettle();

        await tester.enterText(find.byType(TextField), '@released:');
        await tester.pumpAndSettle();
        // Presets are shown alongside the calendar while editing.
        expect(find.text('last 7 days'), findsOneWidget);

        // Manually pick a begin date via a real tap on a day cell — unlike
        // calling onDateChanged directly, this moves actual keyboard focus
        // onto the calendar, matching what a real user interaction does.
        await tester.tap(
          find.descendant(of: find.byType(CalendarDatePicker), matching: find.text('15')),
        );
        await tester.pumpAndSettle();

        // Switch to the end picker and manually pick an end date, again via
        // a real tap.
        final endButton = find
            .descendant(
              of: find.byType(DateRangeInput),
              matching: find.byType(TextButton),
            )
            .at(1);
        await tester.tap(endButton);
        await tester.pumpAndSettle();
        await tester.tap(
          find.descendant(of: find.byType(CalendarDatePicker), matching: find.text('20')),
        );
        await tester.pumpAndSettle();

        // Commit via Enter, as a user would after finishing a manual pick.
        await tester.sendKeyEvent(LogicalKeyboardKey.enter);
        await tester.pumpAndSettle();

        expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

        // Inspect the committed field state directly rather than re-tapping
        // into the UI, so a wrong/duplicate commit is reported as itself
        // rather than masked by a follow-up interaction.
        final chip = tester.widget<lucene.QueryerFilterChip>(find.byType(lucene.QueryerFilterChip));
        final range = chip.filter as ParserResultRange<DateTime>;

        // The exact begin/end month/year aren't controlled (both calendars
        // open on "now"), but the picked days (15th and 20th, 5 days apart)
        // distinguish a manual pick from any preset ("last 7/30/365 days",
        // all of which end "now" and span a different number of days).
        expect(
          range.field.current.min.day,
          equals(15),
          reason: 'expected the committed begin date to reflect the manually-picked day, not a preset',
        );
        expect(
          range.field.current.max.day,
          equals(20),
          reason: 'expected the committed end date to reflect the manually-picked day, not a preset',
        );
        expect(tester.takeException(), isNull);
      },
    );

    testWidgets('opening a Boolean chip requests no focus and does not throw', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.Boolean('hd', false, false, (_) {})]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@');
      await tester.pumpAndSettle();
      await tester.tap(find.text('hd'));
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      final focusBefore = tester.binding.focusManager.primaryFocus;

      // Boolean fields have no editor — tapping the chip must be a no-op.
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();

      expect(tester.binding.focusManager.primaryFocus, equals(focusBefore));
      expect(tester.takeException(), isNull);
    });
  });
}
