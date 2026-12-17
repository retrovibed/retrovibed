import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/authn/api.dart' as api;
import 'package:retrovibed/authn/authenticated.dart';
import 'package:retrovibed/authn/authz.context.dart';
import 'package:retrovibed/authn/cache.dart';
import 'package:retrovibed/authn/local.only.guard.dart';
import 'package:retrovibed/authn/api.scope.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta.dart' as meta;

void main() {
  group('LocalOnlyGuard', () {
    testWidgets('does not mount the guarded widget until the session follows the meta token', (
      WidgetTester tester,
    ) async {
      var guest = true;
      late BuildContext inside;

      await tester.pumpWidget(
        MaterialApp(
          home: Material(
            child: ds.loading.Pending(
              SessionAPI(
                login: () async => api.Authed(profiles: const []),
                signup: () async => api.Session(),
                current: (token) async => api.Session(),
                child: AuthzCache<AuthzMeta>(
                  current: (context, {host}) => Future.value(
                    meta.AuthzResponse(
                      bearer: 'bearer',
                      token: meta.Token(
                        localOnly: guest,
                        exp: fixnum.Int64(DateTime.now().add(const Duration(hours: 1)).millisecondsSinceEpoch ~/ 1000),
                      ),
                    ),
                  ),
                  Authenticated(
                    LocalOnlyGuard(
                      Builder(
                        builder: (context) {
                          inside = context;
                          return const Text('guest');
                        },
                      ),
                      (child) => const Text('guarded'),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('guest'), findsOneWidget);

      // logging in: the meta token stops being a guest before the session has been replaced.
      guest = false;
      await inside.authz.meta.refresh();
      await tester.pumpAndSettle();

      expect(
        find.text('guarded'),
        findsNothing,
        reason: 'the guarded widget would call the cloud with an empty session',
      );
      expect(find.text('guest'), findsOneWidget);

      inside.session.replace(
        api.Session(
          token: 'session-token',
          profile: meta.Profile(id: 'profile-1'),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('guarded'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });
}
