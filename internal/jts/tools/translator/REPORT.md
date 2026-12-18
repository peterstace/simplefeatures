# Translation Report

Stubbed members: 25

| Count | Reason |
| ----- | ------ |
| 10 | runtime junit.TestSuite_new_Class |
| 4 | runtime javaruntime.ObjectOutputStream_new_OutputStream |
| 3 | runtime javaruntime.ObjectInputStream_new_InputStream |
| 2 | runtime javaruntime.Class.GetClassLoader |
| 2 | runtime javaruntime.Class.GetResourceAsStream_String |
| 2 | runtime javaruntime.Method.Invoke_Object_ObjectArr |
| 1 | runtime javaruntime.Class.GetMethod_String_ClassArr |
| 1 | runtime javaruntime.Class.IsAssignableFrom_Class |

## Details

### runtime junit.TestSuite_new_Class

- org.locationtech.jts.algorithm.ConvexHullTest.suite
- org.locationtech.jts.geom.GeometryCollectionImplTest.suite
- org.locationtech.jts.geom.GeometryImplTest.suite
- org.locationtech.jts.geom.IntersectionMatrixTest.suite
- org.locationtech.jts.geom.LineStringImplTest.suite
- org.locationtech.jts.geom.MultiPointImplTest.suite
- org.locationtech.jts.geom.PointImplTest.suite
- org.locationtech.jts.geom.PrecisionModelTest.suite
- org.locationtech.jts.io.WKTReaderTest.suite
- org.locationtech.jts.io.WKTWriterTest.suite

### runtime javaruntime.ObjectOutputStream_new_OutputStream

- org.locationtech.jts.geom.impl.CoordinateSequenceTestBase.serialize_CoordinateSequence
- org.locationtech.jts.io.SerializabilityTest.testSerializable
- test.jts.geom.TestSerializable.writeData_List
- test.jts.util.SerializationUtil.serialize_Object

### runtime javaruntime.ObjectInputStream_new_InputStream

- org.locationtech.jts.geom.impl.CoordinateSequenceTestBase.deserialize_byteArr
- test.jts.geom.TestSerializable.readData_List
- test.jts.util.SerializationUtil.deserialize_byteArr

### runtime javaruntime.Class.GetClassLoader

- org.locationtech.jts.util.TestBuilderProxy.init
- test.jts.TestFiles.getResourceFilePath_String

### runtime javaruntime.Class.GetResourceAsStream_String

- org.locationtech.jts.algorithm.InteriorPointTest.checkInteriorPointResource_String
- org.locationtech.jts.operation.union.CascadedPolygonUnionFileTest.runTestResource_String_double

### runtime javaruntime.Method.Invoke_Object_ObjectArr

- org.locationtech.jts.util.TestBuilderProxy.showIndicator_Geometry
- org.locationtech.jts.util.TestBuilderProxy.showIndicator_Geometry_Color

### runtime javaruntime.Class.GetMethod_String_ClassArr

- org.locationtech.jts.util.Debug.instancePrintObject_Object

### runtime javaruntime.Class.IsAssignableFrom_Class

- org.locationtech.jts.geom.util.GeometryExtracter.toGeometryType_Class
