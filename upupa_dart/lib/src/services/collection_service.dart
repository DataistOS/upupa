// upupa_dart/lib/src/services/collection_service.dart
import 'base_service.dart';
import '../client.dart';
import '../models/collection.dart';
import '../models/field.dart';

class CollectionService extends BaseService {
  CollectionService(UpupaClient client) : super(client);

  Future<List<Collection>> getCollections() async {
    final response = await client.sendGet('/api/v1/collections');
    final data = handleResponse(response);

    if (data is List) {
      return data
          .map(
            (jsonItem) => Collection.fromJson(jsonItem as Map<String, dynamic>),
          )
          .toList();
    }
    return [];
  }

  Future<Collection> getOne(String collectionName) async {
    final response = await client.sendGet(
      '/api/v1/collections/$collectionName',
    );
    final data = handleResponse(response) as Map<String, dynamic>;
    return Collection.fromJson(data);
  }

  Future<Collection> createCollection(
    String name, {
    String type = 'base',
    List<Field>? schema,
  }) async {
    final response = await client.sendPost(
      '/api/v1/collections',
      body: {
        'name': name,
        'type': type,
        if (schema != null) 'schema': schema.map((f) => f.toJson()).toList(),
      },
    );
    final data = handleResponse(response) as Map<String, dynamic>;
    return Collection.fromJson(data);
  }

  Future<Collection> updateSchema(
    String collectionName,
    List<Field> schema,
  ) async {
    final response = await client.sendPatch(
      '/api/v1/collections/$collectionName',
      body: {'schema': schema.map((f) => f.toJson()).toList()},
    );
    final data = handleResponse(response) as Map<String, dynamic>;
    return Collection.fromJson(data);
  }

  Future<void> deleteCollection(String collectionName) async {
    final response = await client.sendDelete(
      '/api/v1/collections/$collectionName',
    );
    handleResponse(response);
  }
}
