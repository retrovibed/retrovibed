import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/design.kit/inputs/temporal/instance.dart';
import 'package:retrovibed/design.kit/inputs/temporal/range.calendar.dart';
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
    testWidgets('pressing enter after typing a date commits chip', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Timestamp.auto('published', timex.epoch, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@published:2025-06-01');
      await tester.pumpAndSettle();
      expect(find.byType(Instance), findsOneWidget);

      // Enter should commit the typed value as a chip.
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
      expect(find.byType(Instance), findsOneWidget);
      expect(find.byType(TextFormField), findsNothing);

      // Tap the instance to open its boxes.
      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      expect(find.byType(TextFormField), findsWidgets);

      // Press Enter inside the boxes — queryer must not throw or consume it.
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
      await tester.enterText(find.byType(TextField), '@published:2025-06-01');
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      // Open the edit panel via chip press.
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();
      expect(find.byType(Instance), findsOneWidget);

      // Type a different day into the instance — the panel must remain open.
      await tester.tap(find.byType(OutlinedButton));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).at(2), '20');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(find.byType(Instance), findsOneWidget, reason: 'edit panel must stay open after picking a date');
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
      await tester.enterText(find.byType(TextField), '@published:2025-06-01');
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      // Open the edit panel via chip press.
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();
      expect(find.byType(Instance), findsOneWidget);

      // Press Enter — should accept the date and close the panel.
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();

      expect(find.byType(Instance), findsNothing, reason: 'edit panel must close after Enter accepts the date');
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

      // Commit a Timestamp chip by typing the value and accepting it.
      await tester.enterText(find.byType(TextField), '@published:2025-06-01');
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      // Open the edit panel via chip press.
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();
      expect(find.byType(Instance), findsOneWidget);

      // Close the edit panel with Enter, the panel covers the chip so it can not be toggled.
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();
      expect(find.byType(Instance), findsNothing);

      // Tab focus traversal must not throw after the panel is removed.
      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    });
  });

  group('Queryer chip editing focus', () {
    testWidgets('tab from an opened Timestamp chip reaches the Instance editor', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [
          lucene.Timestamp.auto('published', timex.epoch, (_) {}),
        ]),
      );
      await tester.pumpAndSettle();

      // Commit a Timestamp chip.
      await tester.enterText(find.byType(TextField), '@published:2025-06-01');
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

      // Open the edit panel via chip press.
      await tester.tap(find.byType(lucene.QueryerFilterChip));
      await tester.pumpAndSettle();
      expect(find.byType(Instance), findsOneWidget);

      // Focus must be reachable inside the Instance by tabbing, not stranded
      // on a wrapper node with no interactive content of its own.
      final instanceElement = tester.element(find.byType(Instance));
      bool isFocusWithinInstance = false;
      for (var i = 0; i < 6 && !isFocusWithinInstance; i++) {
        await tester.sendKeyEvent(LogicalKeyboardKey.tab);
        await tester.pumpAndSettle();
        tester.binding.focusManager.primaryFocus?.context?.visitAncestorElements((el) {
          if (el == instanceElement) {
            isFocusWithinInstance = true;
            return false;
          }
          return true;
        });
      }

      expect(isFocusWithinInstance, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('opening a DateRange chip shows the begin and end instances', (tester) async {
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
      expect(find.byType(RangeCalendar), findsOneWidget);
      expect(find.descendant(of: find.byType(RangeCalendar), matching: find.byType(Instance)), findsNWidgets(2));
      // the calendars are closed until their toggle is pressed.
      expect(find.byType(CalendarDatePicker), findsNothing);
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

      final range = tester.element(find.byType(RangeCalendar));
      FocusNode? focused() => tester.binding.focusManager.primaryFocus;
      bool withinRange() {
        var found = false;
        focused()?.context?.visitAncestorElements((el) {
          if (el == range) {
            found = true;
            return false;
          }
          return true;
        });
        return found;
      }

      // tab until focus enters the editor.
      for (var i = 0; i < 8 && !withinRange(); i++) {
        await tester.sendKeyEvent(LogicalKeyboardKey.tab);
        await tester.pumpAndSettle();
      }
      expect(withinRange(), isTrue, reason: 'tab never reached the range editor');
      final first = focused();

      // tab moves on to the next stop within the editor.
      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.pumpAndSettle();
      expect(focused(), isNot(same(first)));
      expect(withinRange(), isTrue);

      // Shift+Tab back — Tab must not be a dead end in either direction once inside an open field editor.
      await tester.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);
      await tester.pumpAndSettle();
      expect(focused(), same(first));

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

      // the list's own focus node holds the focus, the tiles are its children.
      bool focusIsWithinListTile() {
        final ctx = tester.binding.focusManager.primaryFocus?.context;
        if (ctx == null) return false;
        return find.descendant(of: find.byWidget(ctx.widget), matching: find.byType(ListTile)).evaluate().isNotEmpty;
      }

      bool reachedSuggestion = false;
      for (var i = 0; i < 16 && !reachedSuggestion; i++) {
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

      // the list's own focus node holds the focus, the tiles are its children.
      bool focusIsWithinListTile() {
        final ctx = tester.binding.focusManager.primaryFocus?.context;
        if (ctx == null) return false;
        return find.descendant(of: find.byWidget(ctx.widget), matching: find.byType(ListTile)).evaluate().isNotEmpty;
      }

      // Tab past the begin and end instances until focus lands on the suggestion list.
      bool reachedSuggestion = false;
      for (var i = 0; i < 16 && !reachedSuggestion; i++) {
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

      // Open the begin calendar menu, then tab from the calendar into the day grid.
      await tester.tap(find.byIcon(Icons.calendar_today).first);
      await tester.pumpAndSettle();
      for (var i = 0; i < 4; i++) {
        if ((tester.binding.focusManager.primaryFocus?.debugLabel ?? '').startsWith('Day')) break;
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

        // Open the already-committed chip's editor, then the begin calendar menu.
        await tester.tap(find.byType(lucene.QueryerFilterChip));
        await tester.pumpAndSettle();
        await tester.tap(find.byIcon(Icons.calendar_today).first);
        await tester.pumpAndSettle();
        expect(find.byType(CalendarDatePicker), findsOneWidget);

        // Tab until the next month chevron has focus.
        String? tooltip() =>
            tester.binding.focusManager.primaryFocus?.context?.findAncestorWidgetOfExactType<Tooltip>()?.message;
        for (int i = 0; i < 6 && tooltip() != 'Next month'; i++) {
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
        await tester.tapAt(const Offset(5, 5));
        await tester.pumpAndSettle();
        await tester.tap(find.byType(lucene.QueryerFilterChip));
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
      },
    );

    // Note: arrow keys continuing to cycle field-name suggestions while the
    // search box has focus is already covered by the 'Queryer keyboard
    // navigation' group above (e.g. 'arrow down cycles to next suggestion').

    testWidgets(
      'picking begin and end dates from the calendar menus commits the picked range, not the first preset',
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

        // Manually pick a begin date via a real tap on a day cell of the begin calendar menu, which
        // commits the range as a chip.
        await tester.tap(find.byIcon(Icons.calendar_today).first);
        await tester.pumpAndSettle();
        await tester.tap(
          find.descendant(of: find.byType(CalendarDatePicker), matching: find.text('15')),
        );
        await tester.pumpAndSettle();
        expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);

        // Edit the chip, and pick the end date from the end calendar menu, again via a real tap.
        await tester.tap(find.byType(lucene.QueryerFilterChip));
        await tester.pumpAndSettle();
        await tester.tap(find.byIcon(Icons.calendar_today).last);
        await tester.pumpAndSettle();
        await tester.tap(
          find.descendant(of: find.byType(CalendarDatePicker), matching: find.text('20')),
        );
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
          range.field.current.min.toLocal().day,
          equals(15),
          reason: 'expected the committed begin date to reflect the manually-picked day, not a preset',
        );
        expect(
          range.field.current.max.toLocal().day,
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

  group('QueryController.buildTextSpan', () {
    final fields = <lucene.Field>[
      lucene.Number.auto('peers', 0, (_) {}),
      lucene.Boolean.auto('hd', false, (_) {}),
    ];

    // each case draws the controller's span as the text field would, then reads the text of the
    // children coloured in the hint or error colour: (name, typed, caret, plain text, ghost, error).
    for (final c in <(String, String, int, String?, List<String>, List<String>)>[
      ('the hint replaces from the front by length, not value', '@peers:1', 8, '@peers:10', ['0'], []),
      ('an empty value shows the whole hint', '@peers:', 7, null, ['10'], []),
      ('no ghost once what is typed is as long as the hint', '@peers:99', 9, '@peers:99', [], []),
      ('no ghost for a field without a hint', '@hd:', 4, '@hd:', [], []),
      ('no ghost without a field name', 'hello', 5, 'hello', [], []),
      ('what is typed past the valid part is drawn in the error color', '@peers:abc', 10, null, [], ['abc']),
      ('a valid value has no error color', '@peers:42', 9, null, [], []),
    ]) {
      testWidgets(c.$1, (tester) async {
        final ctrl = lucene.QueryController()..fields = fields;
        ctrl.value = TextEditingValue(
          text: c.$2,
          selection: TextSelection.collapsed(offset: c.$3),
        );

        TextSpan? built;
        ThemeData? theme;
        await tester.pumpApp(
          Builder(
            builder: (context) {
              theme = Theme.of(context);
              built = ctrl.buildTextSpan(context: context, withComposing: false);
              return const SizedBox.shrink();
            },
          ),
        );

        final children = built!.children ?? const <InlineSpan>[];
        if (c.$4 != null) expect(built!.toPlainText(), c.$4);
        expect([
          for (final s in children)
            if (s is TextSpan && s.style?.color == theme!.hintColor) s.text ?? '',
        ], c.$5);
        expect([
          for (final s in children)
            if (s is TextSpan && s.style?.color == theme!.colorScheme.error) s.text ?? '',
        ], c.$6);
      });
    }

    testWidgets('no ghost when the caret is not at the end of the text', (tester) async {
      final ctrl = lucene.QueryController()..fields = fields;
      ctrl.value = const TextEditingValue(text: '@peers:1', selection: TextSelection.collapsed(offset: 3));

      TextSpan? built;
      ThemeData? theme;
      await tester.pumpApp(
        Builder(
          builder: (context) {
            theme = Theme.of(context);
            built = ctrl.buildTextSpan(context: context, withComposing: false);
            return const SizedBox.shrink();
          },
        ),
      );

      expect(built!.toPlainText(), '@peers:1');
      expect([
        for (final s in built!.children ?? const <InlineSpan>[])
          if (s is TextSpan && s.style?.color == theme!.hintColor) s.text ?? '',
      ], isEmpty);
    });

    testWidgets('no ghost when a selection is not collapsed', (tester) async {
      final ctrl = lucene.QueryController()..fields = fields;
      ctrl.value = const TextEditingValue(text: '@peers:1', selection: TextSelection(baseOffset: 0, extentOffset: 8));

      TextSpan? built;
      ThemeData? theme;
      await tester.pumpApp(
        Builder(
          builder: (context) {
            theme = Theme.of(context);
            built = ctrl.buildTextSpan(context: context, withComposing: false);
            return const SizedBox.shrink();
          },
        ),
      );

      expect([
        for (final s in built!.children ?? const <InlineSpan>[])
          if (s is TextSpan && s.style?.color == theme!.hintColor) s.text ?? '',
      ], isEmpty);
    });

    testWidgets('the text is exactly what was typed, the ghost is only drawn', (tester) async {
      final ctrl = lucene.QueryController()..fields = fields;
      ctrl.value = const TextEditingValue(text: '@peers:1', selection: TextSelection.collapsed(offset: 8));

      await tester.pumpApp(
        Builder(
          builder: (context) {
            ctrl.buildTextSpan(context: context, withComposing: false);
            return const SizedBox.shrink();
          },
        ),
      );

      expect(ctrl.text, '@peers:1');
    });
  });

  group('Queryer accept', () {
    final fields = <lucene.Field>[
      lucene.Timestamp.auto('after', timex.neginf, (_) {}),
      lucene.Number.auto('peers', 0, (_) {}),
      lucene.Elapsed.auto('runtime', Duration.zero, (_) {}),
    ];

    for (final key in [LogicalKeyboardKey.enter, LogicalKeyboardKey.tab]) {
      group(key.keyLabel, () {
        for (final typed in ['@after:2026-01-15', '@after:2026-01', '@after:2026', '@peers:5', '@runtime:PT30S']) {
          testWidgets('$typed commits a chip and clears the text', (tester) async {
            await tester.pumpApp(lucene.Queryer((_) {}, fields));
            await tester.pumpAndSettle();

            await tester.enterText(find.byType(TextField), typed);
            await tester.pumpAndSettle();
            await tester.sendKeyEvent(key);
            await tester.pumpAndSettle();

            expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);
            expect(tester.widget<TextField>(find.byType(TextField)).controller!.text, isEmpty);
            expect(tester.takeException(), isNull);
          });
        }

        for (final typed in ['@after:2026-01-15-', '@peers:abc', '@runtime:abc']) {
          testWidgets('$typed is not committed and stays typed', (tester) async {
            await tester.pumpApp(lucene.Queryer((_) {}, fields));
            await tester.pumpAndSettle();

            await tester.enterText(find.byType(TextField), typed);
            await tester.pumpAndSettle();
            await tester.sendKeyEvent(key);
            await tester.pumpAndSettle();

            expect(find.byType(lucene.QueryerFilterChip), findsNothing);
            // tab moves focus on when there is nothing to accept, which can open more text fields.
            expect(tester.widget<TextField>(find.byType(TextField).first).controller!.text, typed);
            expect(tester.takeException(), isNull);
          });
        }
      });
    }

    testWidgets('enter with plain text and no field does not commit a chip', (tester) async {
      await tester.pumpApp(lucene.Queryer((_) {}, fields));
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'hello');
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerFilterChip), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });

  group('Queryer dropdown', () {
    testWidgets('the suggestions are drawn below the search box', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.DateRange.auto('released', timex.Range.everything(), (_) {})]),
        physicalSize: const Size(800, 900),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@released:');
      await tester.pumpAndSettle();

      final box = tester.getRect(find.byType(TextField));
      final suggestion = tester.getRect(find.text('last 7 days'));
      expect(suggestion.top, greaterThanOrEqualTo(box.bottom));
      expect(tester.takeException(), isNull);
    });

    testWidgets('the dropdown pushes the content below the search box down', (tester) async {
      await tester.pumpApp(
        Column(
          children: [
            lucene.Queryer((_) {}, [lucene.DateRange.auto('released', timex.Range.everything(), (_) {})]),
            const Text('below'),
          ],
        ),
        physicalSize: const Size(800, 900),
      );
      await tester.pumpAndSettle();
      final before = tester.getTopLeft(find.text('below'));

      await tester.enterText(find.byType(TextField), '@released:');
      await tester.pumpAndSettle();

      expect(tester.getTopLeft(find.text('below')).dy, greaterThan(before.dy));
    });

    testWidgets('a calendar menu opens inside the dropdown without an exception', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.DateRange.auto('released', timex.Range.everything(), (_) {})]),
        physicalSize: const Size(800, 900),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@released:');
      await tester.pumpAndSettle();
      await tester.tap(find.byIcon(Icons.calendar_today).first);
      await tester.pumpAndSettle();

      expect(find.byType(CalendarDatePicker), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('picking a day in the calendar menu commits the range as a chip', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.DateRange.auto('released', timex.Range.everything(), (_) {})]),
        physicalSize: const Size(800, 900),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@released:');
      await tester.pumpAndSettle();
      await tester.tap(find.byIcon(Icons.calendar_today).first);
      await tester.pumpAndSettle();
      await tester.tap(find.descendant(of: find.byType(CalendarDatePicker), matching: find.text('15')));
      await tester.pumpAndSettle();

      expect(find.byType(CalendarDatePicker), findsNothing);
      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('the dropdown is gone once the filter is committed', (tester) async {
      await tester.pumpApp(
        lucene.Queryer((_) {}, [lucene.Number.auto('peers', 0, (_) {})]),
        physicalSize: const Size(800, 900),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), '@peers:5');
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();

      expect(find.byType(lucene.QueryerFilterChip), findsOneWidget);
      expect(find.byType(CalendarDatePicker), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });
}
