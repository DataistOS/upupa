// upupa_frontend/lib/features/collections/models/collection.dart
import 'collection_index.dart';
import 'field.dart';
import 'rule.dart';

class Collection {
  final String id;
  final String name;
  final String type;
  final bool system;
  final DateTime created;
  final DateTime updated;
  final List<Field> schema;
  final List<Rule> rules;
  final List<CollectionIndex> indexes;
  int recordCount;

  Collection({
    required this.id,
    required this.name,
    this.type = 'base',
    required this.system,
    required this.created,
    required this.updated,
    required this.schema,
    required this.rules,
    this.indexes = const [],
    this.recordCount = 0,
  });

  bool get isAuth => type == 'auth';
  bool get isView => type == 'view';
  bool get isBase => type == 'base' || type.isEmpty;

  factory Collection.fromJson(Map<String, dynamic> json) {
    final List<dynamic> schemaJson = json['schema'] ?? [];
    final List<Field> schemaList = schemaJson
        .map((f) => Field.fromJson(f))
        .toList();

    final List<dynamic> rulesJson = json['rules'] ?? [];
    final List<Rule> rulesList = rulesJson
        .map((r) => Rule.fromJson(r))
        .toList();

    final List<dynamic> indexesJson = json['indexes'] ?? [];
    final List<CollectionIndex> indexesList = indexesJson
        .map((i) => CollectionIndex.fromJson(i))
        .toList();

    final rawType = (json['type'] ?? 'base').toString().trim().toLowerCase();

    return Collection(
      id: json['id'] ?? '',
      name: json['name'] ?? '',
      type: rawType.isEmpty ? 'base' : rawType,
      system: json['system'] ?? false,
      created: DateTime.parse(json['created']),
      updated: DateTime.parse(json['updated']),
      schema: schemaList,
      rules: rulesList,
      indexes: indexesList,
      recordCount: json['recordCount'] ?? 0,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'name': name,
      'type': type,
      'system': system,
      'created': created.toIso8601String(),
      'updated': updated.toIso8601String(),
      'schema': schema.map((f) => f.toJson()).toList(),
      'rules': rules.map((r) => r.toJson()).toList(),
      'indexes': indexes.map((i) => i.toJson()).toList(),
      'recordCount': recordCount,
    };
  }
}
