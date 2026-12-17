import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/uuidx.dart' as uuidx;

void main() {
  group('SessionContext', () {
    testWidgets('current is the zero session without an ancestor', (tester) async {
      authn.Session? current;

      await tester.pumpApp(
        Builder(
          builder: (context) {
            current = context.session.current;
            return const SizedBox();
          },
        ),
      );

      expect(uuidx.isMin(uuidx.fromString(current!.account.id)), isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('auto is the zero session without an ancestor', (tester) async {
      authn.Session? resolved;

      await tester.pumpApp(
        Builder(
          builder: (context) {
            context.session.auto.then((v) => resolved = v);
            return const SizedBox();
          },
        ),
      );
      await tester.pumpN(3);

      expect(uuidx.isMin(uuidx.fromString(resolved!.account.id)), isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('request fails as a missing token without an ancestor', (tester) async {
      Object? cause;

      await tester.pumpApp(
        Builder(
          builder: (context) {
            context.session.request(httpx.Request()).catchError((e) {
              cause = e;
              return httpx.Request();
            });
            return const SizedBox();
          },
        ),
      );
      await tester.pumpN(3);

      expect(cause, isA<httpx.MissingTokenError>());
      expect(tester.takeException(), isNull);
    });

    testWidgets('current is the session of the nearest Authenticated once loaded', (tester) async {
      BuildContext? captured;

      await tester.pumpApp(
        ds.loading.Pending(
          authn.SessionAPI(
            login: () async => authn.Authed(profiles: [authn.Authn(token: 'profile-token')]),
            signup: () async => authn.Session(),
            current: (token) async => authn.Session(
              token: 'session-token',
              account: authn.Account(id: 'account-1'),
              expires: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
            ),
            child: authn.Authenticated(
              Builder(
                builder: (context) {
                  captured = context;
                  return const SizedBox();
                },
              ),
            ),
          ),
        ),
      );
      await tester.pumpN(5);

      expect(captured?.session.current.account.id, 'account-1');
      expect(tester.takeException(), isNull);
    });

    testWidgets('auto resolves the session of the nearest Authenticated', (tester) async {
      BuildContext? captured;
      authn.Session? resolved;

      await tester.pumpApp(
        ds.loading.Pending(
          authn.SessionAPI(
            login: () async => authn.Authed(profiles: [authn.Authn(token: 'profile-token')]),
            signup: () async => authn.Session(),
            current: (token) async => authn.Session(
              token: 'session-token',
              account: authn.Account(id: 'account-1'),
              expires: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
            ),
            child: authn.Authenticated(
              Builder(
                builder: (context) {
                  captured = context;
                  return const SizedBox();
                },
              ),
            ),
          ),
        ),
      );
      await tester.pumpN(5);
      captured?.session.auto.then((v) => resolved = v);
      await tester.pumpN(3);

      expect(resolved?.token, 'session-token');
      expect(tester.takeException(), isNull);
    });

    testWidgets('request sets the session token as the bearer', (tester) async {
      BuildContext? captured;
      httpx.Request? request;

      await tester.pumpApp(
        ds.loading.Pending(
          authn.SessionAPI(
            login: () async => authn.Authed(profiles: [authn.Authn(token: 'profile-token')]),
            signup: () async => authn.Session(),
            current: (token) async => authn.Session(
              token: 'session-token',
              account: authn.Account(id: 'account-1'),
              expires: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
            ),
            child: authn.Authenticated(
              Builder(
                builder: (context) {
                  captured = context;
                  return const SizedBox();
                },
              ),
            ),
          ),
        ),
      );
      await tester.pumpN(5);
      captured?.session.request(httpx.Request()).then((v) => request = v);
      await tester.pumpN(3);

      expect(request?.headers, {"Authorization": "Bearer session-token"});
      expect(tester.takeException(), isNull);
    });

    testWidgets('replace swaps the session held by the nearest Authenticated', (tester) async {
      BuildContext? captured;

      await tester.pumpApp(
        ds.loading.Pending(
          authn.SessionAPI(
            login: () async => authn.Authed(profiles: [authn.Authn(token: 'profile-token')]),
            signup: () async => authn.Session(),
            current: (token) async => authn.Session(
              token: 'session-token',
              profile: meta.Profile(id: 'profile-1'),
              expires: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
            ),
            child: authn.Authenticated(
              Builder(
                builder: (context) {
                  captured = context;
                  return const Text('probe');
                },
              ),
            ),
          ),
        ),
      );
      await tester.pumpN(5);
      captured?.session.replace(
        authn.Session(
          token: 'replaced-token',
          profile: meta.Profile(id: 'profile-1'),
          expires: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
        ),
      );
      await tester.pumpN(3);

      expect(captured?.session.current.token, 'replaced-token');
      expect(tester.takeException(), isNull);
    });

    testWidgets('replace with another profile remounts everything below Authenticated', (tester) async {
      BuildContext? captured;

      await tester.pumpApp(
        ds.loading.Pending(
          authn.SessionAPI(
            login: () async => authn.Authed(profiles: [authn.Authn(token: 'profile-token')]),
            signup: () async => authn.Session(),
            current: (token) async => authn.Session(
              token: 'session-token',
              profile: meta.Profile(id: 'profile-1'),
              expires: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
            ),
            child: authn.Authenticated(
              Builder(
                builder: (context) {
                  captured = context;
                  return const Text('probe');
                },
              ),
            ),
          ),
        ),
      );
      await tester.pumpN(5);
      final before = tester.element(find.text('probe'));
      captured?.session.replace(
        authn.Session(
          token: 'replaced-token',
          profile: meta.Profile(id: 'profile-2'),
          expires: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
        ),
      );
      await tester.pumpN(3);

      expect(tester.element(find.text('probe')), isNot(same(before)));
      expect(captured?.session.current.profile.id, 'profile-2');
      expect(tester.takeException(), isNull);
    });

    testWidgets('replace with the same profile rebuilds without remounting', (tester) async {
      BuildContext? captured;

      await tester.pumpApp(
        ds.loading.Pending(
          authn.SessionAPI(
            login: () async => authn.Authed(profiles: [authn.Authn(token: 'profile-token')]),
            signup: () async => authn.Session(),
            current: (token) async => authn.Session(
              token: 'session-token',
              profile: meta.Profile(id: 'profile-1'),
              expires: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
            ),
            child: authn.Authenticated(
              Builder(
                builder: (context) {
                  captured = context;
                  return const Text('probe');
                },
              ),
            ),
          ),
        ),
      );
      await tester.pumpN(5);
      final before = tester.element(find.text('probe'));
      captured?.session.replace(
        authn.Session(
          token: 'replaced-token',
          profile: meta.Profile(id: 'profile-1'),
          expires: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
        ),
      );
      await tester.pumpN(3);

      expect(tester.element(find.text('probe')), same(before));
      expect(tester.takeException(), isNull);
    });

    test('logout continues as a guest, refreshes the meta token, then replaces the session', () async {
      final calls = <String>[];

      final view = authn.SessionView(
        authn.sessions.zero,
        () => Future.value(authn.sessions.zero()),
        (next) => calls.add('replace'),
        api: authn.SessionAPI(
          logout: () {
            calls.add('logout');
            return Future.value();
          },
          child: const SizedBox(),
        ),
        meta: () {
          calls.add('meta');
          return Future.value();
        },
      );

      await view.logout();

      expect(calls, equals(['logout', 'meta', 'replace']));
    });

    test('logout failure leaves the meta token and the session alone', () async {
      final calls = <String>[];

      final view = authn.SessionView(
        authn.sessions.zero,
        () => Future.value(authn.sessions.zero()),
        (next) => calls.add('replace'),
        api: authn.SessionAPI(
          logout: () {
            calls.add('logout');
            return Future.error('unseed failed');
          },
          child: const SizedBox(),
        ),
        meta: () {
          calls.add('meta');
          return Future.value();
        },
      );

      await expectLater(view.logout(), throwsA('unseed failed'));

      expect(calls, equals(['logout']));
    });
  });
}
