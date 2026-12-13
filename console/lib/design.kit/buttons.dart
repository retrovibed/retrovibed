// ignore_for_file: non_constant_identifier_names
import 'buttons/accept.dart';
import 'buttons/copy.dart';
import 'buttons/help.dart';
import 'buttons/link.dart';
import 'buttons/refresh.dart';
import 'buttons/remove.dart';
import 'buttons/search.dart';
import 'buttons/settings.dart';
import 'buttons/split.dart';

abstract class buttons {
  static const Search = SearchButton.new;
  static const Refresh = RefreshButton.new;
  static const Settings = SettingsButton.new;
  static const Link = LinkButton.new;
  static const Remove = RemoveButton.new;
  static const Accept = AcceptButton.new;
  static const Copy = CopyButton.new;
  static const Help = HelpButton.new;
  static const Split = SplitButton.new;
}
