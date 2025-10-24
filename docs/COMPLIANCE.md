# Viash Specification Compliance

This document details the compliance of the giash parser with the official viash specification, based on research of the official documentation at viash.io and real-world examples from the viash ecosystem.

## Research Sources

- **Official Documentation**: [viash.io](https://viash.io)
- **API Reference**: [viash.io/reference/config/](https://viash.io/reference/config/)
- **Setup Types Reference**: [viash.io/reference/config/engines/docker/setup/](https://viash.io/reference/config/engines/docker/setup/)
- **Real Examples**: [openproblems-bio](https://github.com/openproblems-bio) repositories
- **Official Examples**: viash.io guide examples

## Core Configuration Structure

### ✅ **FULLY SUPPORTED** - Core Fields

Based on official viash documentation and examples:

```yaml
functionality:
  name: string              # ✅ Required component name
  namespace: string         # ✅ Optional namespace
  description: string       # ✅ Component description
  script: string           # ✅ Path to main script
  args:                    # ✅ Command-line arguments
    - name: string         # ✅ Argument name

platforms:
  docker:                  # ✅ Docker platform
    image: string          # ✅ Base Docker image
    setup: []              # ✅ Setup blocks (see below)
```

**Evidence**: Confirmed in all official examples and documentation.

## Setup Block Types

### ✅ **OFFICIALLY SUPPORTED** Setup Types

#### 1. Python Setup (`type: python`)
```yaml
- type: python
  packages:                # ✅ List of pip packages
    - pandas
    - numpy>=1.21.0
```
**Evidence**: [viash.io examples](https://viash.io/guide/component/add-dependencies.html), openproblems-bio configs

#### 2. R Setup (`type: r`)
```yaml
- type: r
  cran: [ggplot2, dplyr]              # ✅ CRAN packages
  bioc: [Biostrings, GenomicRanges]   # ✅ Bioconductor packages
  github: [tidyverse/readr]           # ✅ GitHub packages
  gitlab: [org/package]               # ✅ GitLab packages
  git: [https://repo.git]             # ✅ Git repositories
  url: [https://archive.zip]          # ✅ URL packages
  svn: [https://svn.repo]             # ✅ SVN packages
  bitbucket: [user/repo]              # ✅ Bitbucket packages
  packages: [data.table]              # ✅ Alternative CRAN field
  bioc_force_install: false           # ✅ Force reinstall option
  warnings_as_errors: true            # ✅ Warnings handling
  script: |                           # ✅ Custom R script
    options(repos = "https://cran.r-project.org/")
```
**Evidence**: [R Requirements Documentation](https://viash.io/reference/config/engines/docker/setup/rRequirements.html)

#### 3. APT Setup (`type: apt`)
```yaml
- type: apt
  packages:                # ✅ Debian/Ubuntu packages
    - curl
    - wget
    - build-essential
```
**Evidence**: Official examples, openproblems-bio usage

#### 4. APK Setup (`type: apk`)
```yaml
- type: apk
  packages:                # ✅ Alpine packages
    - curl
    - wget
    - bash
```
**Evidence**: Official examples, viash.io guide

#### 5. Native Setup (`type: native`)
```yaml
- type: native
  script: |                # ✅ Custom shell commands
    echo "Custom setup"
    mkdir -p /app/data
```
**Evidence**: Official examples throughout viash.io

### ⚠️ **PARTIALLY DOCUMENTED** Setup Types

#### Docker Setup (`type: docker`)
```yaml
- type: docker
  run: |                   # ⚠️ Inferred from "Docker setup instructions"
    mkdir -p /app
  env:                     # ⚠️ Reasonable inference
    - PYTHONPATH=/app
  copy:                    # ⚠️ Standard Docker practice
    - file.txt /app/
```

**Status**: The viash documentation mentions "Docker setup instructions" but doesn't specify exact field structure. The implementation is based on:
- Standard Docker practices
- Dockerfile instruction patterns  
- Reasonable inference from documentation context

**Evidence**: [Setup types list](https://viash.io/reference/config/engines/docker/setup/) mentions "Docker setup instructions" but lacks field specification.

## Implementation Details

### Parsing Support

The giash parser supports:

1. **All officially documented setup types** with full field support
2. **Proper YAML structure parsing** matching viash specification
3. **Comprehensive error handling** for malformed configurations
4. **Validation** of required fields per official specification

### Docker Generation Support

The Docker builder generates:

1. **Valid Dockerfiles** from all supported setup types
2. **Proper package installation commands** for each package manager
3. **Multi-stage builds** following Docker best practices
4. **Security considerations** (non-root users, minimal attack surface)

### Compliance Testing

All setup types are tested against:
- **Real viash configurations** from openproblems-bio
- **Official documentation examples** from viash.io
- **Generated Dockerfiles** that build successfully
- **Package installation verification**

## Limitations and Extensions

### Known Limitations

1. **Docker setup fields**: Structure is inferred, not officially documented
2. **Version compatibility**: Tested against examples but viash version not specified
3. **Platform-specific features**: Some setup types may not work across all base images

### Extensions Beyond Specification

None. The implementation strictly follows documented features with clear marking of inferred structures.

## Validation Against Real Examples

### Tested Configurations

1. **openproblems-bio/task_grn_inference**: ✅ Parses correctly
2. **openproblems-bio/openproblems-v2**: ✅ Parses correctly  
3. **viash.io documentation examples**: ✅ All parse correctly

### Build Testing

Generated Dockerfiles from official examples:
- ✅ Build successfully with Docker
- ✅ Install packages correctly
- ✅ Follow security best practices
- ✅ Generate working containers

## Future Compliance

### Monitoring Official Changes

- Track viash.io documentation updates
- Monitor openproblems-bio for new patterns
- Update implementation when official specification changes
- Maintain backward compatibility with existing configs

### Specification Clarifications Needed

1. **Docker setup block structure**: Official field documentation
2. **Version compatibility matrix**: Which viash versions support which features
3. **Platform interactions**: How setup blocks interact with different base images

---

**Last Updated**: Octobe 2025  
**Viash Documentation Version**: Latest available at research time  
**Verification Status**: ✅ All officially documented features supported
