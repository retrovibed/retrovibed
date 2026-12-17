import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn/authz.context.dart';
import 'package:retrovibed/meta/api.dart';
import 'login.register.dart';

/// the hamburger's login/logout entry. a guest is offered login, an account logout,
/// each with a menu behind its toggle holding exit, and register for a guest.
/// unknown credentials render nothing.
///
/// the menu is a route above the app, so it cannot see the session, the cache or
/// the modals. [opener] is the context the menu was opened from and is what
/// those are read through.
class Identity extends StatelessWidget {
  final BuildContext opener;

  /// the gap between a button's icon and its label.
  final double gap;

  /// the size of the login/logout split.
  final BoxConstraints? constraints;

  const Identity(this.opener, {super.key, this.constraints, this.gap = 8});

  @override
  Widget build(BuildContext context) {
    final token = opener.authz.meta.token;

    if (!token.available) return const SizedBox.shrink();

    // the split is restyled to read as menu rows, flat and square, with the hamburger menu's outline on its own menu.
    return LoginRegister(opener, constraints: constraints, gap: gap);
  }
}
