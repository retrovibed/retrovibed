import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/profiles.dart' as profiles;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta/api.dart' as meta;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _resolutions = Resolutions.variant();

Future<authn.Session> _mockSession() => Future.value(authn.Session());

Future<meta.Authn> _mockCurrent() => Future.value(meta.Authn());

Future<authn.Session> _failSession() => Future.error(Exception('session error'));

Future<meta.Authn> _failCurrent() => Future.error(Exception('current error'));

authn.Session _held() => authn.Session(profile: meta.Profile(id: 'profile-1'));

// installs the session lookup and the authn lookup the card reads from its scopes.
Widget _scoped(
  Widget child, {
  authn.Session Function() held = _held,
  Future<authn.Session> Function() session = _mockSession,
  Future<meta.Authn> Function() current = _mockCurrent,
}) {
  return authn.SessionAPI.fake(
    authn.SessionData(
      view: authn.SessionView(held, session, (_) {}),
      child: child,
    ),
    authn: current,
  );
}

void main() {
  group('profiles.Card', () {
    group('layout', () {
      testWidgets('renders Account title', (WidgetTester tester) async {
        await tester.pumpApp(
          _scoped(profiles.Card()),
        );
        await tester.pumpAndSettle();

        expect(find.text('Profile'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('renders without overflow in unconstrained environment', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          _scoped(profiles.Card()),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('renders without overflow in constrained environment', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 400, maxHeight: 600),
            child: _scoped(profiles.Card()),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('renders without overflow in Column', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          Column(
            children: [
              Expanded(
                child: _scoped(profiles.Card()),
              ),
            ],
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('renders without overflow in Row', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          Row(
            children: [
              Expanded(
                child: _scoped(profiles.Card()),
              ),
            ],
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('renders without overflow in SizedBox', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          SizedBox(
            width: 400,
            height: 400,
            child: _scoped(profiles.Card()),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('renders with margin without overflow', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 400, maxHeight: 600),
            child: _scoped(profiles.Card(margin: const EdgeInsets.all(16))),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('renders without overflow in small constrained environment', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 175, maxHeight: 215),
            child: _scoped(profiles.Card()),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('renders without overflow in settings grid cell (192x192)', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          SizedBox(
            width: 192,
            height: 192,
            child: _scoped(profiles.Card()),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });
    });

    group('resolutions', () {
      testWidgets('renders without overflow', (WidgetTester tester) async {
        final entry = _resolutions.currentValue!;
        await tester.pumpApp(
          physicalSize: entry.value,
          _scoped(profiles.Card()),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      }, variant: _resolutions);
    });

    group('errors', () {
      testWidgets('shows error when session fails', (WidgetTester tester) async {
        await tester.pumpApp(
          _scoped(profiles.Card(), session: _failSession),
        );
        await tester.pumpAndSettle();

        expect(find.text('an unexpected problem has occurred'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('shows error when current fails', (WidgetTester tester) async {
        await tester.pumpApp(
          _scoped(profiles.Card(), current: _failCurrent),
        );
        await tester.pumpAndSettle();

        expect(find.text('an unexpected problem has occurred'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('displays the guest without any requests when there is no session', (WidgetTester tester) async {
        var requests = 0;

        await tester.pumpApp(
          _scoped(
            profiles.Card(),
            held: authn.sessions.zero,
            session: () {
              requests++;
              return _failSession();
            },
            current: () {
              requests++;
              return _failCurrent();
            },
          ),
        );
        await tester.pumpAndSettle();

        expect(requests, equals(0));
        expect(find.text('an unexpected problem has occurred'), findsNothing);
        expect(find.text('guest'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('shows error when both fail', (WidgetTester tester) async {
        await tester.pumpApp(
          _scoped(profiles.Card(), session: _failSession, current: _failCurrent),
        );
        await tester.pumpAndSettle();

        expect(find.text('an unexpected problem has occurred'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('error renders without overflow in constrained environment', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 300, maxHeight: 400),
            child: _scoped(profiles.Card(), session: _failSession, current: _failCurrent),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('error renders without overflow in small constrained environment', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 175, maxHeight: 215),
            child: _scoped(profiles.Card(), session: _failSession, current: _failCurrent),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });
    });
  });
}
