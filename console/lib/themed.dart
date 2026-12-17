import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta.dart' as meta;

class Themed extends StatelessWidget {
  static TextScaler autoscaling(BuildContext context) {
    return const TextScaler.linear(1.0);
  }

  final Widget child;

  const Themed(this.child, {super.key});

  @override
  Widget build(BuildContext context) {
    const defaults = ds.Defaults.defaults;
    const disabledForeground = WidgetStateProperty<Color?>.fromMap(<WidgetStatesConstraint, Color?>{
      WidgetState.disabled: ds.Defaults.kDisabled,
    });
    const cursor = WidgetStateProperty<MouseCursor>.fromMap(<WidgetStatesConstraint, MouseCursor>{
      WidgetState.disabled: SystemMouseCursors.basic,
      WidgetState.any: WidgetStateMouseCursor.clickable,
    });

    const stylebuttons = ButtonStyle(
      mouseCursor: cursor,
      foregroundColor: disabledForeground,
      iconColor: disabledForeground,
    );

    final query = MediaQuery.of(context);
    final defaultIconSize = ds.Icon.autosize(context);

    return authn.DevelopmentScope(
      meta.UploadScope(
        MediaQuery(
          data: query.copyWith(textScaler: Themed.autoscaling(context)),
          child: MaterialApp(
            debugShowCheckedModeBanner: false,
            darkTheme: ThemeData(
              brightness: Brightness.dark,
              hoverColor: ds.Defaults.kHighlight,
              disabledColor: ds.Defaults.kDisabled,
              extensions: [defaults.copyWith(isCompact: query.size.width < defaults.compact || defaults.mobile)],
              iconTheme: IconThemeData(size: defaultIconSize),
              iconButtonTheme: const IconButtonThemeData(style: stylebuttons),
              textButtonTheme: const TextButtonThemeData(style: stylebuttons),
              outlinedButtonTheme: const OutlinedButtonThemeData(style: stylebuttons),
              elevatedButtonTheme: const ElevatedButtonThemeData(style: stylebuttons),
              filledButtonTheme: const FilledButtonThemeData(style: stylebuttons),
              segmentedButtonTheme: const SegmentedButtonThemeData(style: stylebuttons),
              cardTheme: const CardThemeData(margin: EdgeInsets.all(10.0)),
              inputDecorationTheme: const InputDecorationTheme(
                focusColor: Colors.transparent,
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
                  ds.LoadingGuard(
                    ds.ErrorBoundary(
                      ds.HelpScope(child),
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
