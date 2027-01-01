import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta.dart' as meta;

class Themed extends StatelessWidget {
  static TextScaler autoscaling(BuildContext context) {
    return const TextScaler.linear(1.0);
  }

  final Widget child;

  // builds the gated storage, defaults to the filesystem backed storage.
  final ds.Storage Function() gated;

  const Themed(this.child, {super.key, this.gated = ds.Storage.fs});

  @override
  Widget build(BuildContext context) {
    final theme = ThemeData.dark();
    const defaults = ds.Defaults.defaults;
    const disabledForeground = WidgetStateProperty<Color?>.fromMap(<WidgetStatesConstraint, Color?>{
      WidgetState.disabled: ds.Defaults.kDisabled,
    });
    const cursor = WidgetStateProperty<MouseCursor>.fromMap(<WidgetStatesConstraint, MouseCursor>{
      WidgetState.disabled: SystemMouseCursors.basic,
      WidgetState.any: WidgetStateMouseCursor.clickable,
    });

    final stylebuttons = ButtonStyle(
      // the label is a whole style, it replaces the theme's, so a button reads like the text fields
      // and not like the bold labelLarge.
      textStyle: WidgetStatePropertyAll(Typography.englishLike2021.bodyMedium),
      mouseCursor: cursor,
      foregroundColor: disabledForeground,
      iconColor: disabledForeground,
      overlayColor: const WidgetStateProperty<Color?>.fromMap(<WidgetStatesConstraint, Color?>{
        WidgetState.pressed: ds.Defaults.kSplash,
        WidgetState.hovered: ds.Defaults.kHover,
        WidgetState.focused: ds.Defaults.kHighlight,
        WidgetState.any: null,
      }),
      // only the border takes the focused color, the rest of the button is unchanged.
      side: const WidgetStateProperty<BorderSide?>.fromMap(<WidgetStatesConstraint, BorderSide?>{
        WidgetState.focused: BorderSide(color: ds.Defaults.kHighlight, width: 2),
        WidgetState.any: null,
      }),
      shape: const WidgetStatePropertyAll(
        RoundedRectangleBorder(borderRadius: ds.Defaults.kBorderRadius),
      ),
    );

    final query = MediaQuery.of(context);
    final defaultIconSize = ds.Icon.autosize(context);

    return authn.DevelopmentScope(
      ds.GatedScope(
        create: gated,
        meta.UploadScope(
          MediaQuery(
            data: query.copyWith(textScaler: Themed.autoscaling(context)),
            child: MaterialApp(
              debugShowCheckedModeBanner: false,
              darkTheme: ThemeData(
                brightness: Brightness.dark,
                splashColor: ds.Defaults.kSplash,
                hoverColor: ds.Defaults.kHighlight,
                disabledColor: ds.Defaults.kDisabled,
                extensions: [defaults.copyWith(isCompact: query.size.width < defaults.compact || defaults.mobile)],
                iconTheme: IconThemeData(size: defaultIconSize),
                iconButtonTheme: IconButtonThemeData(
                  style: stylebuttons.copyWith(iconSize: const WidgetStatePropertyAll(18)),
                ),
                textButtonTheme: TextButtonThemeData(style: stylebuttons),
                outlinedButtonTheme: OutlinedButtonThemeData(style: stylebuttons),
                elevatedButtonTheme: ElevatedButtonThemeData(style: stylebuttons),
                filledButtonTheme: FilledButtonThemeData(style: stylebuttons),
                segmentedButtonTheme: SegmentedButtonThemeData(
                  style: stylebuttons.copyWith(
                    shape: const WidgetStatePropertyAll(
                      RoundedRectangleBorder(borderRadius: const BorderRadius.all(Radius.circular(4))),
                    ),
                  ),
                ),
                cardTheme: const CardThemeData(margin: EdgeInsets.all(10.0)),
                inputDecorationTheme: const InputDecorationTheme(
                  focusColor: Colors.transparent,
                ),
                menuTheme: MenuThemeData(
                  style: MenuStyle(
                    mouseCursor: cursor,
                    backgroundColor: WidgetStatePropertyAll(theme.colorScheme.surface),
                    surfaceTintColor: WidgetStatePropertyAll(theme.colorScheme.surface),
                    shadowColor: WidgetStatePropertyAll(Colors.black),
                    alignment: AlignmentDirectional.bottomEnd,
                    padding: WidgetStatePropertyAll(EdgeInsets.zero),
                    elevation: WidgetStatePropertyAll(12),
                    shape: WidgetStatePropertyAll(
                      RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(4),
                      ),
                    ),
                  ),
                ),
                menuButtonTheme: MenuButtonThemeData(
                  style: stylebuttons.copyWith(
                    // the tab bar's unselected icon color.
                    foregroundColor: WidgetStatePropertyAll(theme.colorScheme.onSurfaceVariant),
                    backgroundColor: WidgetStatePropertyAll(theme.colorScheme.surface),
                    surfaceTintColor: WidgetStatePropertyAll(theme.colorScheme.surface),
                    shadowColor: WidgetStatePropertyAll(Colors.black),
                    visualDensity: VisualDensity.standard,
                    iconSize: WidgetStatePropertyAll(24),
                    alignment: AlignmentDirectional.centerStart,
                    padding: WidgetStatePropertyAll(EdgeInsets.symmetric(horizontal: ds.Defaults.kPaddingDouble)),
                    side: WidgetStatePropertyAll(BorderSide.none),
                    shape: WidgetStatePropertyAll(RoundedRectangleBorder()),
                  ),
                ),
                popupMenuTheme: const PopupMenuThemeData(mouseCursor: cursor),
                listTileTheme: const ListTileThemeData(mouseCursor: cursor),
                sliderTheme: SliderThemeData(
                  overlayShape: SliderComponentShape.noOverlay,
                ),
              ),
              themeMode: ThemeMode.dark,
              home: Material(
                child: SafeArea(
                  child: ds.MaterialLegacy(
                    ds.loading.Pending(
                      ds.errors.Boundary(
                        ds.HelpScope(child),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
