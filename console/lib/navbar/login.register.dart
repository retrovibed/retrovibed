import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn/login.dart' as login;
import 'package:retrovibed/authn/authz.context.dart';
import 'package:retrovibed/authn/api.scope.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta/api.dart';

class LoginRegister extends StatelessWidget {
  final BuildContext opener;

  const LoginRegister(this.opener, {super.key});

  @override
  Widget build(BuildContext context) {
    final token = opener.authz.meta.token;

    if (!token.available) return const SizedBox.shrink();

    final guest = token.localOnly;

    final Widget btnregister = MenuItemButton(
      leadingIcon: Icon(Icons.person_add),
      // a menu item closes the menu when pressed.
      onPressed: () => login.Login.modal(opener, confirmation: true),
      child: Text("Register"),
    );

    final Widget btnlogin = OutlinedButton.icon(
      icon: const Icon(Icons.login),
      label: Text("Login"),
      onPressed: () {
        // the button is not a menu item, so it does not close the menu itself.
        MenuController.maybeOf(context)?.close();
        login.Login.modal(opener);
      },
    );

    final Widget btnlogout = OutlinedButton.icon(
      icon: Icon(Icons.logout),
      label: Text("Logout"),
      onPressed: () {
        // the button is not a menu item, so it does not close the menu itself.
        MenuController.maybeOf(context)?.close();
        opener.session.logout();
      },
    );

    // the split is restyled to read as menu rows, flat and square, with the hamburger menu's outline on its own menu.
    return ds.buttons.Split(
      current: guest ? btnlogin : btnlogout,
      children: [
        btnregister,
      ],
    );
  }
}
