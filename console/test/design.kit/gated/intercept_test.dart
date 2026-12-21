import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/gated.dart';
import 'package:retrovibed/design.kit/modals.dart' as modals;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

Widget _overlay(void Function(bool) complete) {
  return Column(
    mainAxisSize: MainAxisSize.min,
    children: [
      TextButton(onPressed: () => complete(false), child: const Text('Decline')),
      TextButton(onPressed: () => complete(true), child: const Text('Accept')),
    ],
  );
}

void main() {
  group('GatedIntercept', () {
    testWidgets('blocks the tap from reaching the child until the gate is accepted', (tester) async {
      bool tapped = false;
      final storage = GatedStorage.memory();
      await tester.pumpApp(
        modals.Node(
          GatedScope(
            create: () => storage,
            GatedIntercept(
              TextButton(onPressed: () => tapped = true, child: const Text('child')),
              cacheid: 'test.gated',
              overlay: _overlay,
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      // the catcher's opaque overlay sits in front of the child, so the tap
      // target is intentionally not the Text widget itself.
      await tester.tap(find.text('child'), warnIfMissed: false);
      await tester.pumpAndSettle();

      expect(tapped, isFalse);
      expect(find.text('Accept'), findsOneWidget);

      await tester.tap(find.text('Decline'));
      await tester.pumpAndSettle();

      expect(tapped, isFalse);
      expect(storage.get('test.gated'), isFalse);
      expect(tester.takeException(), isNull);
    });

    testWidgets('consumes the gating tap on accept instead of forwarding it to the child', (tester) async {
      bool tapped = false;
      final storage = GatedStorage.memory();
      await tester.pumpApp(
        modals.Node(
          GatedScope(
            create: () => storage,
            GatedIntercept(
              TextButton(onPressed: () => tapped = true, child: const Text('child')),
              cacheid: 'test.gated',
              overlay: _overlay,
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      // same overlay-over-child situation as above.
      await tester.tap(find.text('child'), warnIfMissed: false);
      await tester.pumpAndSettle();

      expect(tapped, isFalse);

      await tester.tap(find.text('Accept'));
      await tester.pumpAndSettle();

      expect(tapped, isFalse, reason: 'the gating tap is consumed, not replayed onto the child');
      expect(storage.get('test.gated'), isTrue);

      await tester.tap(find.text('child'));
      await tester.pumpAndSettle();

      expect(tapped, isTrue, reason: 'once acknowledged the catcher is dropped and the child is tappable');
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders the child natively with no catcher once already acknowledged', (tester) async {
      bool tapped = false;
      await tester.pumpApp(
        modals.Node(
          GatedScope(
            create: () => GatedStorage.memory({'test.gated': true}),
            GatedIntercept(
              TextButton(onPressed: () => tapped = true, child: const Text('child')),
              cacheid: 'test.gated',
              overlay: _overlay,
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('child'));
      await tester.pumpAndSettle();

      expect(tapped, isTrue);
      expect(find.text('Accept'), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });
}
