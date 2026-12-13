import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/authn/startup.dart' as authn;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('Startup', () {
    testWidgets('starts the daemon and shows the child when credentials exist', (
      WidgetTester tester,
    ) async {
      final calls = <String>[];

      await tester.pumpApp(
        authn.Startup(
          const Text('app content'),
          checkkey: () => Future.value(true),
          guest: () {
            calls.add('guest');
            return Future.value();
          },
          daemon: () {
            calls.add('daemon');
            return Future.value();
          },
        ),
      );
      await tester.pumpAndSettle();

      expect(calls, equals(['daemon']));
      expect(find.text('app content'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('becomes a guest before starting the daemon when there are no credentials', (
      WidgetTester tester,
    ) async {
      final calls = <String>[];

      await tester.pumpApp(
        authn.Startup(
          const Text('app content'),
          checkkey: () => Future.value(false),
          guest: () {
            calls.add('guest');
            return Future.value();
          },
          daemon: () {
            calls.add('daemon');
            return Future.value();
          },
        ),
      );
      await tester.pumpAndSettle();

      expect(calls, equals(['guest', 'daemon']));
      expect(find.text('app content'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('does not show the child until the daemon is serving', (
      WidgetTester tester,
    ) async {
      final serving = Completer<void>();

      await tester.pumpApp(
        authn.Startup(
          const Text('app content'),
          checkkey: () => Future.value(true),
          daemon: () => serving.future,
        ),
      );
      await tester.pump();

      expect(find.text('app content'), findsNothing);

      serving.complete();
      await tester.pumpAndSettle();

      expect(find.text('app content'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('continues when guest fails because another caller created the credentials', (
      WidgetTester tester,
    ) async {
      var daemonCalled = false;

      await tester.pumpApp(
        authn.Startup(
          const Text('app content'),
          checkkey: () => Future.value(false),
          guest: () => Future.error('failed to bootstrap guest'),
          publicKey: () => 'ssh-ed25519 AAAA...',
          daemon: () {
            daemonCalled = true;
            return Future.value();
          },
        ),
      );
      await tester.pumpAndSettle();

      expect(daemonCalled, isTrue);
      expect(find.text('app content'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('shows an error and does not start the daemon when guest fails without credentials', (
      WidgetTester tester,
    ) async {
      var daemonCalled = false;

      await tester.pumpApp(
        authn.Startup(
          const Text('app content'),
          checkkey: () => Future.value(false),
          guest: () => Future.error('failed to bootstrap guest'),
          publicKey: () => '',
          daemon: () {
            daemonCalled = true;
            return Future.value();
          },
        ),
      );
      await tester.pumpAndSettle();

      expect(daemonCalled, isFalse);
      expect(find.text('app content'), findsNothing);
      expect(find.text('an unexpected problem has occurred'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('shows an error when the daemon fails to start and retries on tap', (
      WidgetTester tester,
    ) async {
      var attempts = 0;

      await tester.pumpApp(
        authn.Startup(
          const Text('app content'),
          checkkey: () => Future.value(true),
          daemon: () {
            attempts++;
            return attempts == 1 ? Future.error(Exception('daemon failed')) : Future.value();
          },
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('app content'), findsNothing);
      expect(find.text('an unexpected problem has occurred'), findsOneWidget);

      await tester.tap(find.text('an unexpected problem has occurred'));
      await tester.pumpAndSettle();

      expect(attempts, equals(2));
      expect(find.text('app content'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });
}
