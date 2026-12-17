import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/authn/attribution.cache.dart';
import 'package:retrovibed/billing/api.scope.dart';
import 'package:retrovibed/billing/meta.billing.pb.dart' as billing;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('AttributionCache', () {
    group('token()', () {
      testWidgets('returns token from api', (WidgetTester tester) async {
        BuildContext? capturedCtx;

        await tester.pumpApp(
          ScopeBilling.fake(
            AttributionCache(
              Builder(
                builder: (ctx) {
                  capturedCtx = ctx;
                  return const Text('child');
                },
              ),
            ),
            billing: APIBilling.fake(
              attribution: ({options = const []}) =>
                  Future.value(billing.AttributionTokenResponse(token: 'attr-jwt-token')),
            ),
          ),
        );
        await tester.pumpAndSettle();

        final token = await AttributionCache.token(capturedCtx!);
        expect(token, equals('attr-jwt-token'));
        expect(tester.takeException(), isNull);
      });

      testWidgets('caches token across calls', (WidgetTester tester) async {
        var callCount = 0;
        BuildContext? capturedCtx;

        await tester.pumpApp(
          ScopeBilling.fake(
            AttributionCache(
              Builder(
                builder: (ctx) {
                  capturedCtx = ctx;
                  return const Text('child');
                },
              ),
            ),
            billing: APIBilling.fake(
              attribution: ({options = const []}) {
                callCount++;
                return Future.value(billing.AttributionTokenResponse(token: 'attr-v$callCount'));
              },
            ),
          ),
        );
        await tester.pumpAndSettle();

        final first = await AttributionCache.token(capturedCtx!);
        final second = await AttributionCache.token(capturedCtx!);

        expect(first, equals('attr-v1'));
        expect(second, equals('attr-v1'));
        expect(tester.takeException(), isNull);
      });
    });
  });
}
