import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('AuthzContext', () {
    testWidgets('meta resolves the pending guest token without an ancestor', (tester) async {
      meta.Token? token;

      await tester.pumpWidget(
        MaterialApp(
          home: Builder(
            builder: (context) {
              token = context.authz.meta.token;
              return const SizedBox();
            },
          ),
        ),
      );

      expect(token?.localOnly, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('meta resolves the token from the nearest AuthzCache', (tester) async {
      BuildContext? captured;

      await tester.pumpApp(
        authzCurrent: ({host}) async => meta.AuthzResponse(
          bearer: 'abc',
          token: meta.Token(
            libraryRead: true,
            exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
          ),
        ),
        Builder(
          builder: (context) {
            captured = context;
            return const SizedBox();
          },
        ),
      );
      await tester.pumpN(5);

      expect(captured?.authz.meta.token.libraryRead, isTrue);
      expect(captured?.authz.meta.token.localOnly, isFalse);
      expect(tester.takeException(), isNull);
    });

    testWidgets('meta request sets the bearer header', (tester) async {
      httpx.Request? viaextension;

      await tester.pumpApp(
        authzCurrent: ({host}) async => meta.AuthzResponse(
          bearer: 'abc',
          token: meta.Token(exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600)),
        ),
        Builder(
          builder: (context) {
            context.authz.meta.request(httpx.Request()).then((r) => viaextension = r);
            return const SizedBox();
          },
        ),
      );
      await tester.pumpN(5);

      expect(viaextension?.headers, {"Authorization": "bearer abc"});
      expect(tester.takeException(), isNull);
    });

    testWidgets('meta skips the device scoped token of an AuthedEndpoint', (tester) async {
      BuildContext? captured;

      await tester.pumpApp(
        authzCurrent: ({host}) async => meta.AuthzResponse(
          bearer: 'abc',
          token: meta.Token(
            libraryRead: true,
            exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
          ),
        ),
        authn.AuthedEndpoint(
          initial: meta.Daemon(hostname: 'remote:1'),
          current: (context, {host}) async => meta.AuthzResponse(
            bearer: 'scoped',
            token: meta.Token(
              libraryModify: true,
              exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
            ),
          ),
          Builder(
            builder: (context) {
              captured = context;
              return const SizedBox();
            },
          ),
        ),
      );
      await tester.pumpN(5);

      expect(captured?.authz.meta.token.libraryRead, isTrue);
      expect(captured?.authz.meta.token.libraryModify, isFalse);
      expect(tester.takeException(), isNull);
    });

    testWidgets('meta changed holds the token once it resolves', (tester) async {
      BuildContext? captured;

      await tester.pumpApp(
        authzCurrent: ({host}) async => meta.AuthzResponse(
          bearer: 'abc',
          token: meta.Token(
            libraryRead: true,
            exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
          ),
        ),
        Builder(
          builder: (context) {
            captured = context;
            return const SizedBox();
          },
        ),
      );
      await tester.pumpN(5);

      expect(captured?.authz.meta.changed.value.token.libraryRead, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('meta changed does not fire when a refresh yields the same token', (tester) async {
      BuildContext? captured;
      var fired = 0;
      final exp = fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600);

      await tester.pumpApp(
        authzCurrent: ({host}) async => meta.AuthzResponse(
          bearer: 'abc',
          token: meta.Token(libraryRead: true, exp: exp),
        ),
        Builder(
          builder: (context) {
            captured = context;
            return const SizedBox();
          },
        ),
      );
      await tester.pumpN(5);
      captured?.authz.meta.changed.addListener(() => fired++);

      // the cached token is unexpired, so auto re-resolves the same token.
      await captured?.authz.meta.auto;

      expect(fired, 0);
      expect(tester.takeException(), isNull);
    });

    testWidgets('meta refresh fetches again although the cached token is unexpired', (tester) async {
      BuildContext? captured;
      var fetches = 0;

      await tester.pumpApp(
        authzCurrent: ({host}) async {
          fetches++;
          return meta.AuthzResponse(
            bearer: 'abc$fetches',
            token: meta.Token(
              libraryRead: true,
              exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
            ),
          );
        },
        Builder(
          builder: (context) {
            captured = context;
            return const SizedBox();
          },
        ),
      );
      await tester.pumpN(5);
      final before = fetches;

      // auto keeps the unexpired token.
      await captured?.authz.meta.auto;
      expect(fetches, before);

      final next = await captured!.authz.meta.refresh();

      expect(fetches, before + 1);
      expect(next.bearer, 'abc${before + 1}');
      expect(captured?.authz.meta.current.bearer, 'abc${before + 1}');
      expect(tester.takeException(), isNull);
    });

    testWidgets('a fetch without an ancestor is refused as payment required', (tester) async {
      BuildContext? captured;

      await tester.pumpWidget(
        MaterialApp(
          home: Builder(
            builder: (context) {
              captured = context;
              return const SizedBox();
            },
          ),
        ),
      );

      final payment = isA<http.Response>().having((r) => r.statusCode, 'statusCode', 402);
      await expectLater(captured!.authz.meta.auto, throwsA(payment));
      await expectLater(captured!.authz.cloud.auto, throwsA(payment));
      expect(tester.takeException(), isNull);
    });
  });
}
