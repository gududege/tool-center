/**
 * Data API service layer: inspect and migrate the data directory.
 */

import * as backend from '@bindings/dataapi'
import type {
  DataDirectoryStateDto,
  DataMigrationMode,
  DataMigrationResultDto,
} from '../types'

export const dataApi = {
  async inspect(oldDir: string, newDir: string): Promise<DataDirectoryStateDto> {
    return (await backend.InspectDataDirectory(oldDir, newDir)) as DataDirectoryStateDto
  },

  async migrate(
    oldDir: string,
    newDir: string,
    mode: DataMigrationMode,
  ): Promise<DataMigrationResultDto> {
    return (await backend.MigrateDataDirectory(oldDir, newDir, mode)) as DataMigrationResultDto
  },
}
