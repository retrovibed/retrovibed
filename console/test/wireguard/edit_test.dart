import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/wireguard/edit.dart';
import 'package:retrovibed/wireguard/meta.wireguard.pb.dart';

Wireguard _wireguard({
  String id = 'wg-1',
  String description = 'test config',
  int port = 51820,
}) {
  return Wireguard(id: id, description: description, port: port);
}

// Edit is hosted inside a scrollable list in the app, so mirror that here;
// the full form is taller than the default test viewport.
Widget _host(Widget child) {
  return Scaffold(body: SingleChildScrollView(child: child));
}

void main() {
  group('Edit Widget Tests', () {
    group('layout', () {
      testWidgets('renders without overflow', (WidgetTester tester) async {
        await tester.pumpApp(_host(Edit(_wireguard())));
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
        expect(find.byType(Edit), findsOneWidget);
      });

      testWidgets('renders without overflow in constrained environment', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(
          ConstrainedBox(
            constraints: BoxConstraints(maxWidth: 300, maxHeight: 400),
            child: SingleChildScrollView(child: Edit(_wireguard())),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('displays description and port fields', (
        WidgetTester tester,
      ) async {
        await tester.pumpApp(_host(Edit(_wireguard())));
        await tester.pumpAndSettle();

        expect(find.text('test config'), findsOneWidget);
        expect(find.text('51820'), findsOneWidget);
        expect(find.text('description'), findsOneWidget);
        expect(find.text('port'), findsOneWidget);
      });

      testWidgets('displays delete button', (WidgetTester tester) async {
        await tester.pumpApp(_host(Edit(_wireguard())));
        await tester.pumpAndSettle();

        expect(find.byIcon(Icons.delete), findsOneWidget);
      });
    });

    group('callbacks', () {
      testWidgets('calls onChange when description is modified', (
        WidgetTester tester,
      ) async {
        Wireguard? changed;

        await tester.pumpApp(
          _host(
            Edit(
              _wireguard(),
              onChange: (o, wg) async => changed = wg,
            ),
          ),
        );
        await tester.pumpAndSettle();

        final descField = find.widgetWithText(TextFormField, 'test config');
        await tester.enterText(descField, 'updated config');

        expect(changed, isNotNull);
        expect(changed?.description, 'updated config');
      });

      testWidgets('calls onChange when port is modified', (
        WidgetTester tester,
      ) async {
        Wireguard? changed;

        await tester.pumpApp(
          _host(
            Edit(
              _wireguard(),
              onChange: (o, wg) async => changed = wg,
            ),
          ),
        );
        await tester.pumpAndSettle();

        final portField = find.widgetWithText(TextFormField, '51820');
        await tester.enterText(portField, '12345');

        expect(changed, isNotNull);
        expect(changed?.port, 12345);
      });

      testWidgets('does not call onChange for non-numeric port input', (
        WidgetTester tester,
      ) async {
        Wireguard? changed;

        await tester.pumpApp(
          _host(
            Edit(
              _wireguard(),
              onChange: (o, wg) async => changed = wg,
            ),
          ),
        );
        await tester.pumpAndSettle();

        final portField = find.widgetWithText(TextFormField, '51820');
        await tester.enterText(portField, 'abc');

        expect(changed, isNull);
      });

      testWidgets('only accepts https urls for dns over https', (WidgetTester tester) async {
        final changed = <String>[];

        await tester.pumpApp(
          _host(
            Edit(
              _wireguard()..dnsOverHttps = 'https://192.0.2.1/dns-query',
              onChange: (o, wg) async => changed.add(wg.dnsOverHttps),
            ),
          ),
        );
        await tester.pumpAndSettle();

        final field = find.widgetWithText(TextFormField, 'https://192.0.2.1/dns-query');
        final state = tester.state(field);
        for (final v in ['http://192.0.2.2/dns-query', '192.0.2.2', 'https://']) {
          await tester.enterText(find.byWidget(state.widget), v);
          await tester.pumpAndSettle();
          expect(find.text('must be a https url'), findsOneWidget);
        }
        expect(changed, isEmpty);

        await tester.enterText(find.byWidget(state.widget), 'https://192.0.2.2/dns-query');
        await tester.pumpAndSettle();
        await tester.enterText(find.byWidget(state.widget), '');
        await tester.pumpAndSettle();
        expect(find.text('must be a https url'), findsNothing);
        expect(changed, ['https://192.0.2.2/dns-query', '']);
      });

      testWidgets('handles default onChange', (WidgetTester tester) async {
        await tester.pumpApp(_host(Edit(_wireguard())));
        await tester.pumpAndSettle();

        final descField = find.widgetWithText(TextFormField, 'test config');
        await tester.enterText(descField, 'updated');

        expect(tester.takeException(), isNull);
      });
    });
  });
}
