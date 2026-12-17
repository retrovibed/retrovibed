import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn/login.dart' as login;
import 'package:retrovibed/authn/authz.context.dart';
import 'package:retrovibed/authn/api.scope.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta/api.dart';

class LoginRegister extends StatelessWidget {
  final BuildContext opener;

  /// the gap between a button's icon and its label, matching the hamburger's menu items (8 on desktop's compact density).
  final double gap;

  /// the size of the split, see [ds.buttons.Split].
  final BoxConstraints? constraints;

  const LoginRegister(this.opener, {super.key, this.constraints, this.gap = 8});

  @override
  Widget build(BuildContext context) {
    final token = opener.authz.meta.token;

    if (!token.available) return const SizedBox.shrink();

    final guest = token.localOnly;

    final Widget btnregister = OutlinedButton(
      // a menu item closes the menu when pressed.
      onPressed: () => login.Login.modal(opener, confirmation: true),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        spacing: gap,
        children: [Icon(Icons.person_add),Text("Register")],
      ),
    );

    final Widget btnlogin = OutlinedButton(
      child: Row(
        mainAxisSize: MainAxisSize.min,
        spacing: gap,
        children: [const Icon(Icons.login),Text("Login")],
      ),
      style: ButtonStyle(
        minimumSize: WidgetStatePropertyAll(Size(0, kMinInteractiveDimension)),
      ),
      onPressed: () {
        // the button is not a menu item, so it does not close the menu itself.
        MenuController.maybeOf(context)?.close();
        login.Login.modal(opener);
      },
    );

    final Widget btnlogout = OutlinedButton(
      child: Row(
        mainAxisSize: MainAxisSize.min,
        spacing: gap,
        children: [Icon(Icons.logout),Text("Logout")],
      ),
      style: ButtonStyle(
        minimumSize: WidgetStatePropertyAll(Size(0, kMinInteractiveDimension)),
      ),
      onPressed: () {
        // the button is not a menu item, so it does not close the menu itself.
        MenuController.maybeOf(context)?.close();
        opener.session.logout();
      },
    );

    // the split is restyled to read as menu rows, flat and square, with the hamburger menu's outline on its own menu.
    return ds.buttons.Split(
      constraints: constraints,
      current: guest ? btnlogin : btnlogout,
      children: [
        btnregister,
      ],
    );
  }
}
