#!/bin/bash

# 设置严格模式
set -euo pipefail

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
NC='\033[0m' # 无颜色

# 日志函数
log_info() {
    echo -e "${GREEN}[INFO] $(date +'%Y-%m-%d %H:%M:%S') $1${NC}"
}

log_warn() {
    echo -e "${YELLOW}[WARN] $(date +'%Y-%m-%d %H:%M:%S') $1${NC}"
}

log_error() {
    echo -e "${RED}[ERROR] $(date +'%Y-%m-%d %H:%M:%S') $1${NC}"
}

# 清理函数
cleanup() {
    log_info "清理临时文件..."
    if [ -d "${TMP_DIR:-}" ]; then
        rm -rf "${TMP_DIR}"
        log_info "临时目录 ${TMP_DIR} 已清理"
    fi
}

# 捕获信号，确保清理工作执行
trap cleanup EXIT INT TERM

# 获取脚本目录
get_script_dir() {
    # 兼容不同的 shell 环境
    local dir
    if [[ -n "${BASH_SOURCE[0]}" ]]; then
        dir=$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )
    else
        dir=$(dirname "$(readlink -f "$0")")
    fi
    echo "$dir"
}

# 加载环境变量
load_env() {
    local env_file="${1}/.env"
    if [ ! -f "${env_file}" ]; then
        log_error ".env 文件不存在: ${env_file}"
        exit 1
    fi

    # 移除 Windows 换行符并导出变量
export $(sed 's/\r$//' "${env_file}")

    # 检查 DATA_PATH 是否设置
    if [ -z "${DATA_PATH:-}" ]; then
        log_error "DATA_PATH 环境变量未在 .env 文件中设置"
        exit 1
    fi
}

# 创建数据目录
create_data_dirs() {
    local dirs=($@)
    for dir in "${dirs[@]}"; do
        if [ ! -d "${dir}" ]; then
            log_info "创建目录: ${dir}"
            mkdir -p "${dir}"
        else
            log_info "目录已存在: ${dir}"
        fi
    done

    # 显示目录结构
    log_info "数据目录结构:"
    ls -al "${dirs[@]}"
}

# 创建 Docker 网络
create_docker_network() {
    local network_name="$1"

    log_info "检查 Docker 网络 ${network_name} 是否存在..."
    local network_exists=$(docker network ls --filter name="^${network_name}$" --quiet)

    if [ -z "${network_exists}" ]; then
        log_info "创建 Docker 网络 ${network_name}..."
        if docker network create "${network_name}"; then
            log_info "Docker 网络 ${network_name} 创建成功!"
        else
            log_error "创建 Docker 网络 ${network_name} 失败"
            exit 1
        fi
    else
        log_info "Docker 网络 ${network_name} 已存在"
    fi
}

# 加载 Docker 镜像
load_docker_images() {
    local images_path="$1"
    local tmp_dir="$2"

    # 检查镜像目录是否存在
    if [ ! -d "${images_path}" ]; then
        log_error "镜像目录不存在: ${images_path}"
        exit 1
    fi

    # 准备临时目录
    log_info "准备临时目录: ${tmp_dir}"
    mkdir -p "${tmp_dir}"

    # 遍历镜像目录下的所有 tar.gz 文件
    local gz_files=($(ls -1 "${images_path}"/*.tar.gz 2>/dev/null || true))

    if [ ${#gz_files[@]} -eq 0 ]; then
        log_warn "未找到镜像文件 (*.tar.gz) 在 ${images_path}"
        return
    fi
    for img_file in "${gz_files[@]}"; do
        log_info "正在处理镜像文件: $(basename "${img_file}")"

        # 解压镜像包
        log_info "解压镜像包到临时目录..."
        if ! tar -xzvf "${img_file}" -C "${tmp_dir}"; then
            log_error "解压镜像包失败"
            exit 1
        fi

    done

    # 加载镜像
    log_info "加载 Docker 镜像..."
    local image_files=($(ls -1 "${tmp_dir}"/*.tar 2>/dev/null || true))

    if [ ${#image_files[@]} -eq 0 ]; then
        log_warn "未找到镜像文件 (*.tar) 在 ${tmp_dir}"
        return
    fi

    for img_file in "${image_files[@]}"; do
        log_info "正在加载镜像: $(basename "${img_file}")"
        if docker load -i "${img_file}"; then
            log_info "镜像 $(basename "${img_file}") 加载成功"
        else
            log_error "镜像 $(basename "${img_file}") 加载失败"
        fi
    done
}

# 查找 Docker 容器 ID
find_container_id() {
    local container_pattern="$1"
    local container_id

    # 使用更精确的匹配方式查找容器
    container_id=$(docker ps -a --filter "name=${container_pattern}" --format "{{.ID}}")

    if [ -z "${container_id}" ]; then
        log_error "未找到匹配模式 '${container_pattern}' 的容器"
        return 1
    fi

    # 检查容器是否运行中
    local container_status
    container_status=$(docker inspect --format '{{.State.Running}}' "${container_id}")

    if [ "${container_status}" != "true" ]; then
        log_warn "容器 ${container_id} (匹配 '${container_pattern}') 未运行，尝试启动..."
        if ! docker start "${container_id}"; then
            log_error "启动容器 ${container_id} 失败"
            return 1
        fi
        log_info "容器启动成功，等待 3 秒以确保服务就绪..."
        sleep 3
    fi

    echo "${container_id}"
    return 0
}

# 执行 SQL 文件
execute_sql_file() {
    local sql_file="$1"
    local pgsql_container_id="$2"
    local pgsql_user="$3"
    local pgsql_db="$4"

    if [ ! -f "${sql_file}" ]; then
        log_warn "SQL 文件不存在: ${sql_file}"
        return 1
    fi

    log_info "正在执行 SQL 文件: $(basename "${sql_file}")"

    # 检查文件内容是否为空
    if [ ! -s "${sql_file}" ]; then
        log_warn "SQL 文件为空: ${sql_file}"
        return 0
    fi

    # 执行 SQL 文件，捕获错误
    if ! docker exec -i "${pgsql_container_id}" psql -U "${pgsql_user}" -d "${pgsql_db}" -h localhost --set ON_ERROR_STOP=1 -v VERBOSITY=verbose -a < "${sql_file}"; then
        log_error "执行 SQL 文件 ${sql_file} 失败"
        return 1
    fi

    log_info "SQL 文件 ${sql_file} 执行成功"
    return 0
}

# 执行应用迁移
execute_migration() {
    local app_container_id="$1"

    log_info "正在执行应用迁移升级..."

    # 使用 -i 而不是 -it 以避免 TTY 分配问题
    if ! docker exec -i "${app_container_id}" /app/ylian upgrade migration --scan=true; then
        log_error "应用迁移升级失败"
        return 1
    fi

    log_info "应用迁移升级成功"
    return 0
}

# 执行权限升级
execute_auth() {
    local app_container_id="$1"

    log_info "正在执行权限升级..."

    if ! docker exec -i "${app_container_id}" /app/ylian upgrade auth; then
        log_error "权限迁移升级失败"
        return 1
    fi

    log_info "权限升级成功"
    return 0
}

# 初始化操作
init_operation() {
    local script_dir="$1"
    local tmp_dir="$2"

    log_info "开始初始化操作..."

    # 创建数据目录
    local data_dirs=("${DATA_PATH}/pgsql" "${DATA_PATH}/redis")
    create_data_dirs "${data_dirs[@]}"

    # 创建 Docker 网络
    local network_name="ylian-b2b-network"
    create_docker_network "${network_name}"

    # 加载 Docker 镜像
    local images_path="${script_dir}/lib/"
    load_docker_images "${images_path}" "${tmp_dir}"

    log_info "初始化操作完成!"
}

# 导入 SQL 操作
import_sql_operation() {
    local script_dir="$1"

    log_info "开始导入 SQL 文件..."

    # 查找 PostgreSQL 容器
    local pgsql_container_id
    pgsql_container_id=$(find_container_id "b2b-pgsql")
    if [ $? -ne 0 ]; then
        log_error "查找 PostgreSQL 容器失败，无法继续导入 SQL 文件"
        return 1
    fi
    log_info "PostgreSQL 容器 ID: ${pgsql_container_id}"

    # 执行每个 SQL 文件
    local sql_files=("yinlian.sql" "sys_express_base.sql" "sys_yeepay_bank.sql" "sys_yeepay_bank_branch.sql")
    for sql_file_name in "${sql_files[@]}"; do
       local sql_file="${script_dir}/../manifest/sql/${sql_file_name}"
       if ! execute_sql_file "${sql_file}" "${pgsql_container_id}" "${PGSQL_USER}" "${PGSQL_DB}"; then
           log_error "执行 SQL 文件 ${sql_file_name} 失败"
           return 1
       fi
    done
    log_info "所有 SQL 文件导入完成"
    return 0
}

# 应用迁移操作
migration_operation() {
    # 执行应用迁移
    local app_container_id
    app_container_id=$(find_container_id "b2b-service")
    if [ $? -ne 0 ]; then
        log_error "查找应用容器失败，无法继续迁移操作"
        return 1
    fi
    log_info "应用容器 ID: ${app_container_id}"

    # 执行应用迁移
    if ! execute_migration "${app_container_id}"; then
        log_error "应用迁移操作失败"
        return 1
    fi
    # 执行权限升级
    if ! execute_auth "${app_container_id}"; then
        log_error "权限升级操作失败"
        return 1
    fi
    log_info "应用迁移操作完成!"
    return 0
}

# 初始化完整流程
init_full() {
    local script_dir="$1"
    local tmp_dir="$2"

    if ! init_operation "${script_dir}" "${tmp_dir}"; then
        return 1
    fi

    log_info "初始化完整流程已成功完成!"
    return 0
}

# 升级操作
migrate_operation() {
    local script_dir="$1"

    log_info "开始升级操作..."

    if ! import_sql_operation "${script_dir}"; then
        log_error "升级操作失败"
        return 1
    fi

    if ! migration_operation; then
        log_error "升级操作失败"
        return 1
    fi

    log_info "升级操作已成功完成!"
    return 0
}
# 权限升级操作
auth_operation() {
    local script_dir="$1"

    log_info "开始权限升级操作..."

    # 执行应用迁移
    local app_container_id
    app_container_id=$(find_container_id "b2b-service")
    if [ $? -ne 0 ]; then
        log_error "查找应用容器失败，无法继续迁移操作"
        return 1
    fi
    log_info "应用容器 ID: ${app_container_id}"
    # 执行权限升级
    if ! execute_auth "${app_container_id}"; then
        log_error "权限升级操作失败"
        return 1
    fi

    log_info "升级操作已成功完成!"
    return 0
}

# 显示帮助信息
show_help() {
    echo "使用方法: $0 [选项]"
    echo "选项:"
    echo "  init      执行完整的初始化操作（创建目录、网络、加载镜像）"
    echo "  migrate   执行升级操作"
    echo "  auth      执行权限跟新"
    echo "  -h, --help  显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 init      # 执行完整初始化"
    echo "  $0 migrate   # 执行升级操作"
}

# 主函数
main() {
    # 检查脚本是否有执行权限
    if [ ! -x "$0" ]; then
        log_warn "脚本没有执行权限，正在添加..."
        chmod +x "$0"
    fi

    # 获取脚本目录
    local script_dir=$(get_script_dir)
    log_info "脚本目录: ${script_dir}"

    # 加载环境变量
    load_env "${script_dir}"
    log_info "数据路径: ${DATA_PATH}"

    # 临时目录
    local tmp_dir="/tmp/ylian"

    # 解析命令行参数
    if [ $# -eq 0 ]; then
        show_help
        exit 1
    fi

    case "$1" in
        init)
            init_full "${script_dir}" "${tmp_dir}"
            ;;
        migrate)
            migrate_operation "${script_dir}"
            ;;
        auth)
            auth_operation "${script_dir}"
            ;;
        -h|--help)
            show_help
            ;;
        *)
            log_error "未知选项: $1"
            show_help
            exit 1
            ;;
    esac
}

# 执行主函数
main "$@"