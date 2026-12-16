import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/features.dart';
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:path/path.dart' as p;

Future<void> main() async {
  final root = _findProjectRoot(Directory.current.path);
  final packageName = _readPackageName(root);
  final libDir = Directory(p.join(root, 'lib'));
  final previewDir = Directory(p.join(root, 'preview'));
  final entries = <_PreviewEntry>[];

  await for (final entity in libDir.list(recursive: true)) {
    if (entity is! File || !entity.path.endsWith('.dart')) continue;
    if (entity.path.endsWith('.gen.dart')) continue;

    final result = parseFile(
      path: entity.path,
      featureSet: FeatureSet.latestLanguageVersion(),
    );
    final visitor = _PreviewVisitor(entity.path, libDir.path, packageName);
    result.unit.accept(visitor);
    entries.addAll(visitor.entries);
  }

  entries.sort((a, b) {
    final labelA = a.name ?? a.target;
    final labelB = b.name ?? b.target;
    final byLabel = labelA.toLowerCase().compareTo(labelB.toLowerCase());
    if (byLabel != 0) return byLabel;
    final byExact = labelA.compareTo(labelB);
    if (byExact != 0) return byExact;
    return '${a.importUri}.${a.target}'.compareTo('${b.importUri}.${b.target}');
  });

  final imports = entries.map((e) => e.importUri).toSet().toList()..sort();
  final aliases = <String, String>{
    for (var i = 0; i < imports.length; i++) imports[i]: 'pre$i',
  };

  final buf = StringBuffer()
    ..writeln("import 'package:flutter/widgets.dart';")
    ..writeln()
    ..writeln("import 'package:$packageName/designkit.dart' as ds;")
    ..writeln();

  for (final uri in imports) {
    buf.writeln("import '$uri' as ${aliases[uri]};");
  }

  buf
    ..writeln()
    ..writeln('final List<Widget Function()> discovered = [');
  for (final entry in entries) {
    final prefix = aliases[entry.importUri]!;
    final label = entry.name ?? entry.target;
    final encodedLabel = jsonEncode(label);
    buf.writeln(
      '  () => ds.Accordion(description: Text($encodedLabel), content: $prefix.${entry.target}()),',
    );
  }
  buf.writeln('];');

  await previewDir.create(recursive: true);
  final outPath = p.join(previewDir.path, 'preview.registry.gen.dart');
  await File(outPath).writeAsString(buf.toString());
}

String _findProjectRoot(String startDir) {
  var dir = Directory(p.normalize(startDir));
  while (true) {
    if (File(p.join(dir.path, 'pubspec.yaml')).existsSync()) {
      return dir.path;
    }
    final parent = dir.parent;
    if (parent.path == dir.path) {
      return Directory.current.path;
    }
    dir = parent;
  }
}

String _readPackageName(String rootPath) {
  final lines = File(p.join(rootPath, 'pubspec.yaml')).readAsLinesSync();
  for (final line in lines) {
    final match = RegExp(r'^name:\s*([a-zA-Z0-9_]+)\s*$').firstMatch(line.trim());
    if (match != null) {
      return match.group(1)!;
    }
  }
  throw StateError('Could not find package name in pubspec.yaml');
}

class _PreviewEntry {
  final String importUri;
  final String target;
  final String? name;
  _PreviewEntry(this.importUri, this.target, this.name);
}

class _PreviewVisitor extends RecursiveAstVisitor<void> {
  final String filePath;
  final String libPath;
  final String packageName;
  final List<_PreviewEntry> entries = [];

  _PreviewVisitor(this.filePath, this.libPath, this.packageName);

  String get _packageImport {
    final rel = p.relative(filePath, from: libPath);
    final posixRel = p.posix.joinAll(p.split(rel));
    return 'package:$packageName/$posixRel';
  }

  String? _extractPreviewName(NodeList<Annotation> metadata) {
    for (final a in metadata) {
      final annotationName = a.name.name;
      if (annotationName == 'Preview' || annotationName.endsWith('Preview')) {
        final args = a.arguments?.arguments;
        if (args == null) return null;
        for (final arg in args) {
          if (arg is NamedArgument && arg.name.lexeme == 'name') {
            final expr = arg.argumentExpression;
            if (expr is StringLiteral && expr.stringValue != null) {
              return expr.stringValue;
            }
          }
        }
        return null;
      }
    }
    return null;
  }

  bool _hasPreviewAnnotation(NodeList<Annotation> metadata) {
    return metadata.any((a) {
      final name = a.name.name;
      return name == 'Preview' || name.endsWith('Preview');
    });
  }

  @override
  void visitFunctionDeclaration(FunctionDeclaration node) {
    if (_hasPreviewAnnotation(node.metadata)) {
      entries.add(
        _PreviewEntry(
          _packageImport,
          node.name.lexeme,
          _extractPreviewName(node.metadata),
        ),
      );
    }
    super.visitFunctionDeclaration(node);
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    if (node.isStatic && _hasPreviewAnnotation(node.metadata)) {
      final parent = node.parent;
      if (parent is ClassDeclaration) {
        final className = parent.namePart.typeName.lexeme;
        entries.add(
          _PreviewEntry(
            _packageImport,
            '$className.${node.name.lexeme}',
            _extractPreviewName(node.metadata),
          ),
        );
      }
    }
    super.visitMethodDeclaration(node);
  }

  @override
  void visitClassDeclaration(ClassDeclaration node) {
    final className = node.namePart.typeName.lexeme;
    if (node.body case BlockClassBody body) {
      for (final member in body.members) {
        if (member is ConstructorDeclaration && _hasPreviewAnnotation(member.metadata)) {
          final ctor = member.name == null ? className : '$className.${member.name!.lexeme}';
          entries.add(
            _PreviewEntry(
              _packageImport,
              ctor,
              _extractPreviewName(member.metadata),
            ),
          );
        }
      }
    }
    super.visitClassDeclaration(node);
  }
}
