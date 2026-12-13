import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn/login.dart' as login;
import 'package:retrovibed/authn/authz.context.dart';
import 'package:retrovibed/authn/session.context.dart';
import 'package:retrovibed/design.kit/buttons.dart';
import 'package:retrovibed/meta/api.dart';

/// the hamburger's login/logout entry. a guest is offered login, an account logout,
/// each with a menu behind its toggle holding exit, and register for a guest.
/// unknown credentials render nothing.
///
/// the menu is a route above the app, so it cannot see the session, the cache or
/// the modals. [opener] is the context the menu was opened from and is what
/// those are read through.
class Identity extends StatelessWidget {
  final BuildContext opener;

  /// closes the app, offered in the menu behind the toggle.
  final VoidCallback onExit;

  const Identity(this.opener, {super.key, required this.onExit});

  @override
  Widget build(BuildContext context) {
    final token = opener.authz.meta.token;

    if (!token.available) return const SizedBox.shrink();

    final guest = token.localOnly;

    final theme = Theme.of(context);
    final surface = theme.colorScheme.surface;

    // the same hover, focus and press colors the popup menu's own items resolve from the theme.
    final overlay = WidgetStateProperty.resolveWith<Color?>((states) {
      if (states.contains(WidgetState.pressed)) return theme.splashColor;
      if (states.contains(WidgetState.hovered)) return theme.hoverColor;
      if (states.contains(WidgetState.focused)) return theme.focusColor;
      return null;
    });

    // the split is restyled to read as menu rows, flat and square, with the hamburger menu's outline on its own menu.
    return Theme(
      data: theme.copyWith(
        outlinedButtonTheme: OutlinedButtonThemeData(
          style: ButtonStyle(
            side: WidgetStatePropertyAll(BorderSide.none),
            shape: WidgetStatePropertyAll(RoundedRectangleBorder()),
            foregroundColor: WidgetStatePropertyAll(theme.colorScheme.onSurface),
            overlayColor: overlay,
            textStyle: WidgetStatePropertyAll(theme.textTheme.labelLarge),
            // desktop's compact density would shave the height off the minimum.
            visualDensity: VisualDensity.standard,
            // matches the popup menu's item padding so the icons align.
            padding: WidgetStatePropertyAll(EdgeInsets.symmetric(horizontal: 12)),
            minimumSize: WidgetStatePropertyAll(Size(0, kMinInteractiveDimension)),
            alignment: Alignment.centerLeft,
          ),
        ),
        menuButtonTheme: MenuButtonThemeData(style: ButtonStyle(overlayColor: overlay)),
        menuTheme: MenuThemeData(
          style: MenuStyle(
            padding: WidgetStatePropertyAll(EdgeInsets.zero),
            backgroundColor: WidgetStatePropertyAll(surface),
            surfaceTintColor: WidgetStatePropertyAll(surface),
            elevation: WidgetStatePropertyAll(12),
            shadowColor: WidgetStatePropertyAll(Colors.black),
            shape: WidgetStatePropertyAll(
              RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(4),
                side: BorderSide(color: theme.colorScheme.outlineVariant),
              ),
            ),
          ),
        ),
      ),
      child: buttons.Split(
        spacing: 4,
        // the same row swaps between login and logout.
        current: OutlinedButton.icon(
          icon: Icon(guest ? Icons.login : Icons.logout),
          label: Text(guest ? "Login" : "Logout"),
          onPressed: () {
            // the button is not a menu item, so it does not close the menu itself.
            MenuController.maybeOf(context)?.close();
            guest ? login.Login.modal(opener) : opener.session.logout();
          },
        ),
        children: [
          if (guest)
            MenuItemButton(
              leadingIcon: Icon(Icons.person_add),
              // a menu item closes the menu when pressed.
              onPressed: () => login.Login.modal(opener, confirmation: true),
              child: Text("Register"),
            ),
          MenuItemButton(
            leadingIcon: Icon(Icons.close),
            onPressed: onExit,
            child: Text("Exit"),
          ),
        ],
      ),
    );
  }
}
