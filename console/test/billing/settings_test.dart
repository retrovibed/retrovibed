import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/billing/api.dart' as api;
import 'package:retrovibed/billing/api.scope.dart';
import 'package:retrovibed/billing/registered.dart';
import 'package:retrovibed/billing/settings.dart';
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _resolutions = Resolutions.variant();

api.BillingPlansResponse _plansResponse(List<api.Plan> plans) {
  return api.BillingPlansResponse(plans: plans);
}

api.Plan _plan(String id, {bool hidden = false}) {
  return api.Plan(id: id, token: 'tok.$id', stripeId: id, hidden: hidden);
}

// Settings gates the plan dropdown on context.developer.subscription,
// which is read from the DevelopmentScope ancestor's flags. Without a
// DevelopmentScope ancestor (as in plain pumpApp), those flags default to all-false.
Widget _withLogin(Widget child) {
  return authn.DevelopmentScope(child);
}

void main() {
  group('billing.Settings', () {
    group('layout', () {
      testWidgets('renders plan label', (WidgetTester tester) async {
        await tester.pumpApp(
          _withLogin(
            ScopeBilling.fake(
              Settings(),
              billing: APIBilling.fake(plans: ({options = const []}) => Future.value(_plansResponse([]))),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('plan'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('renders without overflow in constrained environment', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 400, maxHeight: 600),
            child: _withLogin(
              ScopeBilling.fake(
                Settings(),
                billing: APIBilling.fake(plans: ({options = const []}) => Future.value(_plansResponse([]))),
              ),
            ),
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
                child: SingleChildScrollView(
                  child: _withLogin(
                    ScopeBilling.fake(
                      Settings(),
                      billing: APIBilling.fake(plans: ({options = const []}) => Future.value(_plansResponse([]))),
                    ),
                  ),
                ),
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
                child: _withLogin(
                  ScopeBilling.fake(
                    Settings(),
                    billing: APIBilling.fake(plans: ({options = const []}) => Future.value(_plansResponse([]))),
                  ),
                ),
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
            height: 600,
            child: SingleChildScrollView(
              child: _withLogin(
                ScopeBilling.fake(
                  Settings(),
                  billing: APIBilling.fake(plans: ({options = const []}) => Future.value(_plansResponse([]))),
                ),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('renders with custom margin and padding', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          _withLogin(
            ScopeBilling.fake(
              Settings(
                margin: const EdgeInsets.all(8),
                padding: const EdgeInsets.all(8),
              ),
              billing: APIBilling.fake(plans: ({options = const []}) => Future.value(_plansResponse([]))),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('renders with topLeft alignment', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          _withLogin(
            ScopeBilling.fake(
              Settings(alignment: Alignment.topLeft),
              billing: APIBilling.fake(plans: ({options = const []}) => Future.value(_plansResponse([]))),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('renders with center alignment', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          _withLogin(
            ScopeBilling.fake(
              Settings(alignment: Alignment.center),
              billing: APIBilling.fake(plans: ({options = const []}) => Future.value(_plansResponse([]))),
            ),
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
          _withLogin(
            ScopeBilling.fake(
              Settings(),
              billing: APIBilling.fake(plans: ({options = const []}) => Future.value(_plansResponse([]))),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('plan'), findsOneWidget);
        expect(tester.takeException(), isNull);
      }, variant: _resolutions);
    });

    group('plans', () {
      testWidgets('populates dropdown from API response', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          _withLogin(
            ScopeBilling.fake(
              Settings(),
              billing: APIBilling.fake(
                plans: ({options = const []}) => Future.value(
                  _plansResponse([
                    _plan('plans.free'),
                    _plan('plans.founder'),
                  ]),
                ),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(find.text('free'), findsOneWidget);
        expect(find.text('founder'), findsNothing);

        await tester.tap(find.text('free'));
        await tester.pumpAndSettle();
        expect(find.text('free'), findsExactly(2));
        expect(find.text('founder'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('hides hidden plans from dropdown', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          _withLogin(
            ScopeBilling.fake(
              Settings(),
              billing: APIBilling.fake(
                plans: ({options = const []}) => Future.value(
                  _plansResponse([
                    _plan('plans.free'),
                    _plan('plans.personal.2025', hidden: true),
                    _plan('plans.founder'),
                  ]),
                ),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('free'), findsOneWidget);
        expect(find.text('founder'), findsNothing);

        await tester.tap(find.text('free'));
        await tester.pumpAndSettle();
        expect(find.text('free'), findsExactly(2));
        expect(find.text('founder'), findsOneWidget);
        expect(find.text('personal'), findsNothing);
        expect(tester.takeException(), isNull);
      });

      testWidgets('shows current hidden plan in dropdown', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          _withLogin(
            ScopeBilling.fake(
              Registered(Settings()),
              billing: APIBilling.fake(
                plans: ({options = const []}) => Future.value(
                  _plansResponse([
                    _plan('plans.free'),
                    _plan('plans.personal.2025', hidden: true),
                    _plan('plans.founder'),
                  ]),
                ),
                lookup: ({options = const []}) => Future.value(
                  api.BillingLookupResponse(
                    billing: api.Billing(planId: 'plans.personal.2025', customerId: 'derpy'),
                  ),
                ),
                create: ({options = const []}) => Future.error(Exception('not called')),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        await tester.tap(find.text('personal'));
        await tester.pumpAndSettle();
        expect(find.text('personal'), findsExactly(2));
        expect(tester.takeException(), isNull);
      });

      testWidgets('shows error widget on API failure', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          _withLogin(
            ScopeBilling.fake(
              Settings(),
              billing: APIBilling.fake(
                plans: ({options = const []}) => Future.error(Exception('plans unavailable')),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('an unexpected problem has occurred'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('clears error on retry tap', (WidgetTester tester) async {
        var callCount = 0;
        await tester.pumpApp(
          _withLogin(
            ScopeBilling.fake(
              Settings(),
              billing: APIBilling.fake(
                plans: ({options = const []}) {
                  callCount++;
                  if (callCount == 1) return Future.error(Exception('fail'));
                  return Future.value(_plansResponse([_plan('plans.free')]));
                },
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('an unexpected problem has occurred'), findsOneWidget);

        await tester.tap(find.text('an unexpected problem has occurred'));
        await tester.pumpAndSettle();

        expect(find.text('an unexpected problem has occurred'), findsNothing);
        expect(tester.takeException(), isNull);
      });
    });
  });
}
