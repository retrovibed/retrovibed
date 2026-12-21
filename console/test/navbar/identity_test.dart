import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/authn/login.dart' as login;
import 'package:retrovibed/design.kit/gated.dart';
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/navbar/identity.dart';
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('Identity', () {
    testWidgets('registered guest is offered login and not logout', (tester) async {
      await tester.pumpApp(
        authzCurrent: ({host}) async => meta.AuthzResponse(
          token: meta.Token(
            localOnly: true,
            exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
          ),
        ),
        GatedScope(
          create: () => Storage.memory({login.Login.gatedregistered: true}),
          MenuAnchor(
            menuChildren: [
              SizedBox(width: 168, child: Builder(builder: (context) => Identity(context))),
            ],
            builder: (context, controller, _) => IconButton(icon: Icon(Icons.menu), onPressed: controller.open),
          ),
        ),
      );
      await tester.pumpN(5);
      await tester.tap(find.byType(IconButton));
      await tester.pumpAndSettle();

      expect(find.text("Login"), findsOneWidget);
      expect(find.text("Register"), findsNothing);
      expect(find.text("Logout"), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('registered guest finds register behind the split toggle', (tester) async {
      await tester.pumpApp(
        authzCurrent: ({host}) async => meta.AuthzResponse(
          token: meta.Token(
            localOnly: true,
            exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
          ),
        ),
        GatedScope(
          create: () => Storage.memory({login.Login.gatedregistered: true}),
          MenuAnchor(
            menuChildren: [
              SizedBox(width: 168, child: Builder(builder: (context) => Identity(context))),
            ],
            builder: (context, controller, _) => IconButton(icon: Icon(Icons.menu), onPressed: controller.open),
          ),
        ),
      );
      await tester.pumpN(5);
      await tester.tap(find.byType(IconButton));
      await tester.pumpAndSettle();

      expect(find.text("Register"), findsNothing);

      await tester.tap(find.text("»"));
      await tester.pumpAndSettle();

      expect(find.text("Register"), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('unregistered guest is offered register with login behind the split toggle', (tester) async {
      await tester.pumpApp(
        authzCurrent: ({host}) async => meta.AuthzResponse(
          token: meta.Token(
            localOnly: true,
            exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
          ),
        ),
        MenuAnchor(
          menuChildren: [
            SizedBox(width: 168, child: Builder(builder: (context) => Identity(context))),
          ],
          builder: (context, controller, _) => IconButton(icon: Icon(Icons.menu), onPressed: controller.open),
        ),
      );
      await tester.pumpN(5);
      await tester.tap(find.byType(IconButton));
      await tester.pumpAndSettle();

      expect(find.text("Register"), findsOneWidget);
      expect(find.text("Login"), findsNothing);

      await tester.tap(find.text("»"));
      await tester.pumpAndSettle();

      expect(find.text("Login"), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('account is offered logout and not login', (tester) async {
      await tester.pumpApp(
        authzCurrent: ({host}) async => meta.AuthzResponse(
          token: meta.Token(
            localOnly: false,
            exp: fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
          ),
        ),
        MenuAnchor(
          menuChildren: [
            SizedBox(width: 168, child: Builder(builder: (context) => Identity(context))),
          ],
          builder: (context, controller, _) => IconButton(icon: Icon(Icons.menu), onPressed: controller.open),
        ),
      );
      await tester.pumpN(5);
      await tester.tap(find.byType(IconButton));
      await tester.pumpAndSettle();

      expect(find.text("Logout"), findsOneWidget);
      expect(find.text("Login"), findsNothing);
      expect(find.text("Register"), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('unknown credentials render neither login nor logout', (tester) async {
      await tester.pumpApp(
        authzCurrent: ({host}) async => meta.AuthzResponse(token: meta.Token(localOnly: false)),
        MenuAnchor(
          menuChildren: [
            SizedBox(width: 168, child: Builder(builder: (context) => Identity(context))),
          ],
          builder: (context, controller, _) => IconButton(icon: Icon(Icons.menu), onPressed: controller.open),
        ),
      );
      await tester.pumpN(5);
      await tester.tap(find.byType(IconButton));
      await tester.pumpAndSettle();

      expect(find.text("Login"), findsNothing);
      expect(find.text("Logout"), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });
}
