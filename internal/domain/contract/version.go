package contract

// MachineEnvelopeSchemaVersion 是 CLI 机器输出信封的结构版本，ContractVersion 是 CLI
// 契约兼容级别；两者与 Provider 无关的契约放在一起，保证所有输出读取同一组值。
const (
	MachineEnvelopeSchemaVersion = 1
	ContractVersion              = 23
)
