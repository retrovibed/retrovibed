import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/authn/api.dart' as api;
import 'package:retrovibed/authn/api.scope.dart';
import 'package:retrovibed/authn/authz.context.dart';
import 'package:retrovibed/authn/cache.dart';
import 'package:retrovibed/authn/local.only.guard.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/meta/api.deeppool.dart' as deeppool;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

fixnum.Int64 _futureExpiry() =>
    fixnum.Int64(DateTime.now().add(const Duration(hours: 1)).millisecondsSinceEpoch ~/ 1000);

fixnum.Int64 _pastExpiry() =>
    fixnum.Int64(DateTime.now().subtract(const Duration(hours: 1)).millisecondsSinceEpoch ~/ 1000);

deeppool.AuthzResponse _response(String bearer, fixnum.Int64 expires) {
  return deeppool.AuthzResponse(
    bearer: bearer,
    token: deeppool.Token(exp: expires),
  );
}

void main() {
  group('AuthzCloud', () {
    testWidgets('never returns an empty token', (WidgetTester tester) async {
      BuildContext? capturedCtx;

      await tester.pumpApp(
        AuthzCache<AuthzCloud>.lazy(
          Builder(
            builder: (ctx) {
              capturedCtx = ctx;
              return const Text('child');
            },
          ),
          current: (context, {host}) => Future.value(_response('bearer-token', _futureExpiry())),
        ),
      );
      await tester.pumpAndSettle();

      final token = await capturedCtx!.authz.cloud.auto;
      expect(token.bearer, isNotEmpty);
      expect(tester.takeException(), isNull);
    });

    testWidgets('does not fetch until the first auto()', (WidgetTester tester) async {
      var callCount = 0;
      BuildContext? capturedCtx;

      await tester.pumpApp(
        AuthzCache<AuthzCloud>.lazy(
          Builder(
            builder: (ctx) {
              capturedCtx = ctx;
              return const Text('child');
            },
          ),
          current: (context, {host}) {
            callCount++;
            return Future.value(_response('lazy-bearer', _futureExpiry()));
          },
        ),
      );
      await tester.pumpAndSettle();

      expect(callCount, equals(0));
      expect(find.text('child'), findsOneWidget);

      await capturedCtx!.authz.cloud.auto;
      expect(callCount, equals(1));
      expect(tester.takeException(), isNull);
    });

    testWidgets('keeps its child when the fetch fails', (WidgetTester tester) async {
      BuildContext? capturedCtx;

      await tester.pumpApp(
        AuthzCache<AuthzCloud>.lazy(
          Builder(
            builder: (ctx) {
              capturedCtx = ctx;
              return const Text('child');
            },
          ),
          current: (context, {host}) => Future.error(Exception('deeppool authz unavailable')),
        ),
      );
      await tester.pumpAndSettle();

      await expectLater(capturedCtx!.authz.cloud.auto, throwsException);
      await tester.pumpAndSettle();

      expect(find.text('child'), findsOneWidget);
      expect(find.byType(ds.Cause), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('is not shadowed by the meta token', (WidgetTester tester) async {
      BuildContext? capturedCtx;

      await tester.pumpApp(
        AuthzCache<AuthzCloud>.lazy(
          Builder(
            builder: (ctx) {
              capturedCtx = ctx;
              return const Text('child');
            },
          ),
          current: (context, {host}) => Future.value(_response('cloud-bearer', _futureExpiry())),
        ),
      );
      await tester.pumpAndSettle();

      final cloud = await capturedCtx!.authz.cloud.auto;
      final metatoken = await capturedCtx!.authz.meta.auto;
      expect(cloud.bearer, equals('cloud-bearer'));
      expect(metatoken.bearer, isNot(equals('cloud-bearer')));
      expect(tester.takeException(), isNull);
    });

    group('token', () {
      testWidgets('reflects api response after first auto()', (WidgetTester tester) async {
        BuildContext? capturedCtx;

        await tester.pumpApp(
          AuthzCache<AuthzCloud>.lazy(
            Builder(
              builder: (ctx) {
                capturedCtx = ctx;
                return const Text('child');
              },
            ),
            current: (context, {host}) => Future.value(_response('cached-bearer', _futureExpiry())),
          ),
        );
        await tester.pumpAndSettle();

        final token = await capturedCtx!.authz.cloud.auto;
        await tester.pumpAndSettle();

        expect(token.bearer, equals('cached-bearer'));
        expect(capturedCtx!.authz.cloud.current.bearer, equals('cached-bearer'));
        expect(tester.takeException(), isNull);
      });
    });

    group('failed refresh', () {
      testWidgets('propagates the underlying error instead of caching an empty bearer', (WidgetTester tester) async {
        BuildContext? capturedCtx;
        final failure = Exception('deeppool authz unavailable');

        await tester.pumpApp(
          AuthzCache<AuthzCloud>.lazy(
            Builder(
              builder: (ctx) {
                capturedCtx = ctx;
                return const Text('child');
              },
            ),
            current: (context, {host}) => Future.error(failure),
          ),
        );
        await tester.pumpAndSettle();

        await expectLater(capturedCtx!.authz.cloud.auto, throwsA(failure));
        expect(capturedCtx!.authz.cloud.current.bearer, isEmpty);
        expect(tester.takeException(), isNull);
      });

      testWidgets('does not overwrite a previously cached bearer on a later failure', (WidgetTester tester) async {
        var callCount = 0;
        BuildContext? capturedCtx;

        await tester.pumpApp(
          AuthzCache<AuthzCloud>.lazy(
            Builder(
              builder: (ctx) {
                capturedCtx = ctx;
                return const Text('child');
              },
            ),
            current: (context, {host}) {
              callCount++;
              if (callCount == 1) {
                return Future.value(_response('good-bearer', _pastExpiry()));
              }
              return Future.error(Exception('deeppool authz unavailable'));
            },
          ),
        );
        await tester.pumpAndSettle();

        final firstToken = await capturedCtx!.authz.cloud.auto;
        await tester.pumpAndSettle();
        expect(firstToken.bearer, equals('good-bearer'));

        await expectLater(capturedCtx!.authz.cloud.auto, throwsException);
        await tester.pumpAndSettle();

        expect(capturedCtx!.authz.cloud.current.bearer, equals('good-bearer'));
        expect(tester.takeException(), isNull);
      });

      testWidgets('request rejects with the underlying error rather than MissingTokenError', (
        WidgetTester tester,
      ) async {
        BuildContext? capturedCtx;
        final failure = Exception('deeppool authz unavailable');

        await tester.pumpApp(
          AuthzCache<AuthzCloud>.lazy(
            Builder(
              builder: (ctx) {
                capturedCtx = ctx;
                return const Text('child');
              },
            ),
            current: (context, {host}) => Future.error(failure),
          ),
        );
        await tester.pumpAndSettle();

        final option = capturedCtx!.authz.cloud.request;
        final request = httpx.Request();
        await expectLater(option(request), throwsA(failure));
        expect(request.headers['Authorization'], isNull);
        expect(tester.takeException(), isNull);
      });
    });

    group('request', () {
      testWidgets('sets a non-empty authorization header', (WidgetTester tester) async {
        BuildContext? capturedCtx;

        await tester.pumpApp(
          AuthzCache<AuthzCloud>.lazy(
            Builder(
              builder: (ctx) {
                capturedCtx = ctx;
                return const Text('child');
              },
            ),
            current: (context, {host}) => Future.value(_response('bearer-option-token', _futureExpiry())),
          ),
        );
        await tester.pumpAndSettle();

        final option = capturedCtx!.authz.cloud.request;
        final request = httpx.Request();
        await option(request);

        expect(request.headers['Authorization'], isNotNull);
        expect(request.headers['Authorization'], contains('bearer-option-token'));
        expect(tester.takeException(), isNull);
      });
    });

    group('expiration', () {
      testWidgets('re-fetches token when current token is expired', (WidgetTester tester) async {
        var callCount = 0;
        BuildContext? capturedCtx;

        await tester.pumpApp(
          AuthzCache<AuthzCloud>.lazy(
            Builder(
              builder: (ctx) {
                capturedCtx = ctx;
                return const Text('child');
              },
            ),
            current: (context, {host}) {
              callCount++;
              return Future.value(_response('bearer-call-$callCount', _pastExpiry()));
            },
          ),
        );
        await tester.pumpAndSettle();

        final firstToken = await capturedCtx!.authz.cloud.auto;
        await tester.pumpAndSettle();
        expect(callCount, equals(1));
        expect(firstToken.bearer, equals('bearer-call-1'));

        final secondToken = await capturedCtx!.authz.cloud.auto;
        await tester.pumpAndSettle();

        expect(callCount, equals(2));
        expect(secondToken.bearer, equals('bearer-call-2'));
        expect(tester.takeException(), isNull);
      });

      testWidgets('does not re-fetch when token is still valid', (WidgetTester tester) async {
        var callCount = 0;
        BuildContext? capturedCtx;

        await tester.pumpApp(
          AuthzCache<AuthzCloud>.lazy(
            Builder(
              builder: (ctx) {
                capturedCtx = ctx;
                return const Text('child');
              },
            ),
            current: (context, {host}) {
              callCount++;
              return Future.value(_response('valid-bearer', _futureExpiry()));
            },
          ),
        );
        await tester.pumpAndSettle();

        final firstToken = await capturedCtx!.authz.cloud.auto;
        await tester.pumpAndSettle();
        expect(callCount, equals(1));
        expect(firstToken.bearer, equals('valid-bearer'));

        final token = await capturedCtx!.authz.cloud.auto;
        await tester.pumpAndSettle();

        expect(callCount, equals(1));
        expect(token.bearer, equals('valid-bearer'));
        expect(tester.takeException(), isNull);
      });
    });
  });

  group('LocalOnlyGuard', () {
    meta.AuthzResponse localMetaResponse(bool localOnly) => meta.AuthzResponse(
      bearer: 'meta-bearer',
      token: meta.Token()
        ..localOnly = localOnly
        ..exp = _futureExpiry(),
    );

    testWidgets('does not mount the cloud cache while the local identity is local_only', (
      WidgetTester tester,
    ) async {
      await tester.pumpWidget(
        MaterialApp(
          // the guard holds back the cloud until the session has followed the meta token.
          builder: (context, child) => SessionData(
            view: SessionView(
              () => api.Session(
                token: 'session-token',
                profile: meta.Profile(id: 'profile-1'),
              ),
              () => Future.value(
                api.Session(
                  token: 'session-token',
                  profile: meta.Profile(id: 'profile-1'),
                ),
              ),
              (next) {},
            ),
            child: child!,
          ),
          home: Material(
            child: ds.loading.Pending(
              AuthzCache<AuthzMeta>(
                LocalOnlyGuard(
                  const Text('protected'),
                  (child) => AuthzCache<AuthzCloud>.lazy(child, current: (context, {host}) => meta.authz.fake()),
                ),
                current: (context, {host}) => Future.value(localMetaResponse(true)),
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('protected'), findsOneWidget);
      expect(find.byType(AuthzCache<AuthzCloud>), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('mounts the cloud cache once the local token is not local_only', (WidgetTester tester) async {
      await tester.pumpWidget(
        MaterialApp(
          // the guard holds back the cloud until the session has followed the meta token.
          builder: (context, child) => SessionData(
            view: SessionView(
              () => api.Session(
                token: 'session-token',
                profile: meta.Profile(id: 'profile-1'),
              ),
              () => Future.value(
                api.Session(
                  token: 'session-token',
                  profile: meta.Profile(id: 'profile-1'),
                ),
              ),
              (next) {},
            ),
            child: child!,
          ),
          home: Material(
            child: ds.loading.Pending(
              AuthzCache<AuthzMeta>(
                LocalOnlyGuard(
                  const Text('protected'),
                  (child) => AuthzCache<AuthzCloud>.lazy(child, current: (context, {host}) => meta.authz.fake()),
                ),
                current: (context, {host}) => Future.value(localMetaResponse(false)),
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('protected'), findsOneWidget);
      expect(find.byType(AuthzCache<AuthzCloud>), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('reacts when the meta token refreshes from local_only to a registered account', (
      WidgetTester tester,
    ) async {
      var localOnly = true;

      await tester.pumpWidget(
        MaterialApp(
          // the guard holds back the cloud until the session has followed the meta token.
          builder: (context, child) => SessionData(
            view: SessionView(
              () => api.Session(
                token: 'session-token',
                profile: meta.Profile(id: 'profile-1'),
              ),
              () => Future.value(
                api.Session(
                  token: 'session-token',
                  profile: meta.Profile(id: 'profile-1'),
                ),
              ),
              (next) {},
            ),
            child: child!,
          ),
          home: Material(
            child: ds.loading.Pending(
              AuthzCache<AuthzMeta>(
                LocalOnlyGuard(
                  const Text('protected'),
                  (child) => AuthzCache<AuthzCloud>.lazy(child, current: (context, {host}) => meta.authz.fake()),
                ),
                current: (context, {host}) => Future.value(localMetaResponse(localOnly)),
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byType(AuthzCache<AuthzCloud>), findsNothing);

      localOnly = false;
      tester.element(find.text('protected')).authz.meta.refresh();
      await tester.pump(); // let the new Cached reach AuthzTokenData before forcing a fetch on it
      // refresh() kicks off a fetch of its own, so the pump above already re-parents
      // 'protected' under the guard. resolve a fresh element instead of reusing the
      // one captured before it, which is deactivated by then.
      await tester.element(find.text('protected')).authz.meta.auto;
      await tester.pumpAndSettle();

      expect(find.byType(AuthzCache<AuthzCloud>), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('reacts when the meta token refreshes from a registered account to local_only', (
      WidgetTester tester,
    ) async {
      var localOnly = false;

      await tester.pumpWidget(
        MaterialApp(
          // the guard holds back the cloud until the session has followed the meta token.
          builder: (context, child) => SessionData(
            view: SessionView(
              () => api.Session(
                token: 'session-token',
                profile: meta.Profile(id: 'profile-1'),
              ),
              () => Future.value(
                api.Session(
                  token: 'session-token',
                  profile: meta.Profile(id: 'profile-1'),
                ),
              ),
              (next) {},
            ),
            child: child!,
          ),
          home: Material(
            child: ds.loading.Pending(
              AuthzCache<AuthzMeta>(
                LocalOnlyGuard(
                  const Text('protected'),
                  (child) => AuthzCache<AuthzCloud>.lazy(child, current: (context, {host}) => meta.authz.fake()),
                ),
                current: (context, {host}) => Future.value(localMetaResponse(localOnly)),
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byType(AuthzCache<AuthzCloud>), findsOneWidget);

      localOnly = true;
      tester.element(find.text('protected')).authz.meta.refresh();
      await tester.pump(); // let the new Cached reach AuthzTokenData before forcing a fetch on it
      // refresh() kicks off a fetch of its own, so the pump above already re-parents
      // 'protected' out of the guard. resolve a fresh element instead of reusing the
      // one captured before it, which is deactivated by then.
      await tester.element(find.text('protected')).authz.meta.auto;
      await tester.pumpAndSettle();

      expect(find.byType(AuthzCache<AuthzCloud>), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });
}
